package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestPublishRequiresExplicitSimulation(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"publish", "core"},
		{"publish", "--dry-run"},
		{"publish", "core", "--dry-run", "--dry-run"},
		{"publish", "--dry-run", "--force", "core"},
		{"prepare", "--dry-run", "core"},
		{"status", "core", "--dry-run"},
	} {
		code, out, _ := runCLI(t.TempDir(), args...)
		if code != 2 || out != "" {
			t.Fatalf("unexpected result for %q: %d %q", args, code, out)
		}
	}
	code, out, diag := runCLI(t.TempDir(), "publish", "--help")
	if code != 0 || !strings.Contains(out, "publish --dry-run") || diag != "" {
		t.Fatalf("unexpected help: %d %q %q", code, out, diag)
	}
}

func TestPublishDryRunChecksPreparationWithoutPushing(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial commit")
	target := f.extractPackage()
	f.createDistribution(target)
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()
	local := f.extractPackage()

	checkFailure := func(want string) {
		t.Helper()
		code, out, diag := runCLI(f.directory, "publish", "core", "--dry-run", "--json")
		if code != 1 || out != "" || !strings.Contains(diag, want) {
			t.Fatalf("expected %q: %d %q %q", want, code, out, diag)
		}
	}
	gitOutput := func(args ...string) string {
		t.Helper()
		value, err := f.repository.Run(context.Background(), args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	checkFailure("read preparation")
	if code, _, diag := runCLI(f.directory, "prepare", "core"); code != 0 {
		t.Fatalf("prepare failed: %s", diag)
	}
	refs := gitOutput("for-each-ref", "refs/nomadrelay/")
	before := gitOutput("status", "--porcelain")
	code, out, diag := runCLI(f.directory, "publish", "--dry-run", "core", "--json")
	var result report
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &result) != nil ||
		!result.DryRun || result.Local != local || result.Target != target || result.Ref != preparedCore {
		t.Fatalf("unexpected dry run: %d %q %q", code, out, diag)
	}
	code, out, diag = runCLI(f.directory, "publish", "core", "--dry-run", "--plain")
	if code != 0 || !strings.Contains(out, "no push") || diag != "" {
		t.Fatalf("unexpected plain output: %d %q %q", code, out, diag)
	}
	if refs != gitOutput("for-each-ref", "refs/nomadrelay/") ||
		before != gitOutput("status", "--porcelain") ||
		target != gitOutput("--git-dir=../distribution.git", "rev-parse", "refs/heads/main") {
		t.Fatal("dry run changed refs, checkout or destination")
	}

	writeConfigurationFile(t, f.directory, `{"packages":{"core":{"prefix":"packages/core","remote":"../missing.git","branch":"main"}}}`)
	checkFailure("changed package configuration")
	f.writeConfiguration()
	f.commitDistribution("Remote", "Advance remote")
	checkFailure("remote branch changed")
	f.commitPackage("Third", "Advance source")
	checkFailure("prepared commit differs")
}

func TestPrepareRollsBackOnMetadataConflict(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Second", "Update")
	f.writeConfiguration()

	ctx := context.Background()
	_, err := f.repository.Run(ctx, "update-ref", "refs/nomadrelay/preparation-meta/core", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	code, out, diag := runCLI(f.directory, "prepare", "core")
	if code != 1 || out != "" || !strings.Contains(diag, "preparation-meta/core") {
		t.Fatalf("unexpected conflict: %d %q %q", code, out, diag)
	}
	refs, err := f.repository.Run(ctx, "for-each-ref", preparedCore)
	if err != nil || refs != "" {
		t.Fatalf("partial preparation: %q %v", refs, err)
	}
}
