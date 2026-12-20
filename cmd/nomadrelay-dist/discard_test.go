package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

func TestDiscardLocalPreparation(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial")
	ctx := context.Background()
	head, err := f.repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.commitPackage("Second", "Update")
	local := f.extractPackage()

	create := func(name string) {
		t.Helper()
		p := git.Preparation{Name: name, Commit: local}
		if _, err := f.repository.CreatePreparedRef(ctx, p, head); err != nil {
			t.Fatal(err)
		}
	}
	read := func(args ...string) string {
		t.Helper()
		value, err := f.repository.Run(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	create("core")
	create("core-v2")
	before := read("status", "--porcelain")
	branch := read("rev-parse", "HEAD")
	cache := read("for-each-ref", "refs/nomadrelay/cache/")
	other := read("for-each-ref", "refs/nomadrelay/prepared/core-v2", "refs/nomadrelay/preparation-meta/core-v2")

	// Intentionally omit the configuration file and any remote.
	code, out, diag := runCLI(f.directory, "discard", "core", "--json", "--verbose")
	var result map[string]string
	if code != 0 || json.Unmarshal([]byte(out), &result) != nil ||
		result["package"] != "core" || result["status"] != "discarded" ||
		result["discarded_commit"] != local || !strings.Contains(diag, local) {
		t.Fatalf("unexpected discard: %d %q %q", code, out, diag)
	}
	if read("for-each-ref", preparedCore, "refs/nomadrelay/preparation-meta/core") != "" ||
		read("rev-parse", "HEAD") != branch || read("status", "--porcelain") != before ||
		read("for-each-ref", "refs/nomadrelay/cache/") != cache ||
		read("for-each-ref", "refs/nomadrelay/prepared/core-v2", "refs/nomadrelay/preparation-meta/core-v2") != other {
		t.Fatal("unexpected repository changes")
	}

	code, out, diag = runCLI(f.directory, "discard", "core")
	if code != 1 || out != "" || !strings.Contains(diag, "no local preparation") {
		t.Fatalf("unexpected repeated discard: %d %q %q", code, out, diag)
	}

	create("core")
	code, out, diag = runCLI(f.directory, "discard", "--plain", "core")
	if code != 0 || out != "core: discarded\n" || diag != "" {
		t.Fatalf("unexpected plain output: %d %q %q", code, out, diag)
	}
}

func TestDiscardRejectsUnsafeReferences(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	ctx := context.Background()
	runGit := func(args ...string) string {
		t.Helper()
		out, err := f.repository.Run(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	reject := func(name, reason string) {
		t.Helper()
		before := runGit("for-each-ref")
		code, out, diag := runCLI(f.directory, "discard", name)
		if code != 1 || out != "" || !strings.Contains(diag, reason) || before != runGit("for-each-ref") {
			t.Fatalf("expected %q: %d %q %q", reason, code, out, diag)
		}
	}

	reject("../main", "invalid preparation name")
	runGit("update-ref", preparedCore, "HEAD")
	reject("core", "incomplete preparation")
	meta := "refs/nomadrelay/preparation-meta/core"
	runGit("update-ref", meta, "HEAD")
	reject("core", "unexpected object type")
	runGit("update-ref", meta, "HEAD:packages/core/core.txt")
	reject("core", "invalid preparation metadata")
	runGit("symbolic-ref", preparedCore, runGit("symbolic-ref", "HEAD"))
	reject("core", "symbolic reference")
}

func TestDiscardHasOnlyOneWinner(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	ctx := context.Background()
	id := f.extractPackage()
	if _, err := f.repository.CreatePreparedRef(ctx, git.Preparation{Name: "core", Commit: id}, id); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan int, 2)
	for range 2 {
		go func() {
			<-start
			code, _, _ := runCLI(f.directory, "discard", "core")
			results <- code
		}()
	}
	close(start)
	a, b := <-results, <-results
	if a+b != 1 {
		t.Fatalf("expected one success and one refusal, got %d and %d", a, b)
	}
}

func TestDiscardUsage(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"discard"}, {"discard", "core", "other"}, {"discard", "core", "--dry-run"}} {
		if code, _, _ := runCLI(t.TempDir(), args...); code != 2 {
			t.Fatalf("expected usage error for %q", args)
		}
	}
	if code, out, _ := runCLI(t.TempDir(), "discard", "--help"); code != 0 || !strings.Contains(out, "discard") {
		t.Fatalf("unexpected help: %d %q", code, out)
	}
}
