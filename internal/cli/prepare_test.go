package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

const preparedCore = "refs/nomadrelay/prepared/core"

func TestPreparePinsOnlyAnUpdate(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial package")
	original := f.extractPackage()
	f.createDistribution(original)
	f.writeConfiguration()

	gitOutput := func(args ...string) string {
		t.Helper()
		value, err := f.repository.Run(context.Background(), args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	code, out, diag := runCLI(f.directory, "prepare", "core", "--plain")
	if code != 0 || out != "core: up to date\n" || diag != "" {
		t.Fatalf("unexpected no-op: %d %q %q", code, out, diag)
	}
	if gitOutput("for-each-ref", "refs/nomadrelay/prepared/") != "" {
		t.Fatal("unexpected preparation for identical commits")
	}

	f.commitPackage("Second", "Update core")
	want := f.extractPackage()
	head := gitOutput("rev-parse", "HEAD")
	before := gitOutput("status", "--porcelain")
	code, out, diag = runCLI(f.directory, "prepare", "--json", "core")
	var result report
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &result) != nil ||
		result.Ref != preparedCore || result.Local != want || result.Target != original ||
		result.Status != "update available" || result.Ahead != 1 {
		t.Fatalf("unexpected preparation: %d %q %q", code, out, diag)
	}

	if gitOutput("rev-parse", preparedCore) != want ||
		gitOutput("rev-parse", "HEAD") != head || gitOutput("status", "--porcelain") != before ||
		gitOutput("--git-dir=../distribution.git", "rev-parse", "refs/heads/main") != original {
		t.Fatal("unexpected preparation, checkout or remote change")
	}

	f.commitPackage("Third", "Another update")
	code, out, diag = runCLI(f.directory, "prepare", "core")
	if code != 1 || out != "" || !strings.Contains(diag, preparedCore) ||
		gitOutput("rev-parse", preparedCore) != want {
		t.Fatalf("expected protected preparation: %d %q %q", code, out, diag)
	}
}

func TestPrepareReportsExistingPreparation(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial package")
	original := f.extractPackage()
	f.createDistribution(original)
	f.commitPackage("Second", "Update core")
	f.writeConfiguration()

	ctx := context.Background()

	gitOutput := func(args ...string) string {
		t.Helper()

		value, err := f.repository.Run(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}

		return value
	}

	const metadataRef = "refs/nomadrelay/preparation-meta/core"

	code, _, diag := runCLI(
		f.directory,
		"prepare",
		"core",
		"--plain",
	)

	if code != exitSuccess {
		t.Fatalf("initial preparation failed: %d %q", code, diag)
	}

	preparedBefore := gitOutput("rev-parse", "--verify", preparedCore)
	metadataBefore := gitOutput("rev-parse", "--verify", metadataRef)
	headBefore := gitOutput("rev-parse", "HEAD")

	tests := []struct {
		name string
		flag string
	}{
		{name: "plain output", flag: "--plain"},
		{name: "JSON output", flag: "--json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(
				f.directory,
				"prepare",
				"core",
				tt.flag,
			)

			if code != exitFailure {
				t.Fatalf("expected exit code %d, got %d", exitFailure, code)
			}

			if stdout != "" {
				t.Error("expected empty stdout")
			}

			const expected = "Package \"core\" is already prepared.\n" +
				"Run nomade-dist discard core before preparing it again.\n"

			if stderr != expected {
				t.Errorf("expected diagnostic %q, got %q", expected, stderr)
			}

			if gitOutput("rev-parse", "--verify", preparedCore) != preparedBefore {
				t.Error("existing preparation was modified")
			}

			if gitOutput("rev-parse", "--verify", metadataRef) != metadataBefore {
				t.Error("existing preparation metadata was modified")
			}

			if gitOutput("rev-parse", "HEAD") != headBefore {
				t.Error("monorepo HEAD was modified")
			}

			if gitOutput(
				"--git-dir=../distribution.git",
				"rev-parse",
				"refs/heads/main",
			) != original {
				t.Error("distribution was modified")
			}
		})
	}
}

func TestPrepareRejectsUnsafeHistories(t *testing.T) {
	for _, reason := range []string{"distribution ahead", "diverged histories", "unrelated histories"} {
		t.Run(reason, func(t *testing.T) {
			t.Parallel()

			f := newStatusFixture(t)
			f.commitPackage("First", "Initial package")
			if reason == "unrelated histories" {
				f.createUnrelatedDistribution("First")
			} else {
				f.createDistribution(f.extractPackage())
				f.commitDistribution("Remote", "Update remote")
				if reason == "diverged histories" {
					f.commitPackage("Local", "Local update")
				}
			}
			f.writeConfiguration()
			code, out, diag := runCLI(f.directory, "prepare", "core")
			if code != 1 || out != "" || !strings.Contains(diag, reason) {
				t.Fatalf("unexpected refusal: %d %q %q", code, out, diag)
			}
			refs, err := f.repository.Run(context.Background(), "for-each-ref", "refs/nomadrelay/prepared/")
			if err != nil || refs != "" {
				t.Fatalf("unexpected refs %q: %v", refs, err)
			}
		})
	}
}

func TestPreparedReferenceHasOneWriter(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial package")
	first := f.extractPackage()
	f.commitPackage("Second", "Next package")
	second := f.extractPackage()

	ctx := context.Background()
	start := make(chan struct{})
	winners := make(chan string, 2)
	for _, id := range []string{first, second} {
		go func(commit string) {
			<-start
			ref, err := f.repository.CreatePreparedRef(ctx, git.Preparation{Name: "core", Commit: commit}, first)
			if err == nil && ref == preparedCore {
				winners <- commit
			} else {
				winners <- ""
			}
		}(id)
	}
	close(start)
	a, b := <-winners, <-winners
	if (a == "") == (b == "") {
		t.Fatalf("expected exactly one successful writer, got %q and %q", a, b)
	}
	actual, err := f.repository.ResolveCommit(ctx, preparedCore)
	if err != nil || (actual != a && actual != b) || actual == "" {
		t.Fatalf("unexpected winner: %q %v", actual, err)
	}
}
