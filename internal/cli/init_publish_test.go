package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestInitPublishesOnlyExtractedHistory checks the actual bare repository
// independently of the report returned by the command.
func TestInitPublishesOnlyExtractedHistory(t *testing.T) {
	t.Parallel()

	f := newInitializationFixture(t)
	ctx := context.Background()
	want := f.extractPackage()
	head, err := f.repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if head == want {
		t.Fatal("fixture must distinguish package history from monorepo history")
	}

	code, out, diag := runCLI(f.directory, "init", "core", "--yes", "--json", "--pretty")
	if code != exitSuccess || diag != "" {
		t.Fatalf("initialization failed (%d): %s", code, diag)
	}
	var got report
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Pushed || got.DryRun || got.Status != "initialized" ||
		got.Target != want || got.Local != want || got.Branch != "main" || got.Package != "core" {
		t.Fatalf("unexpected verified result: %+v", got)
	}

	code, out, _ = runCLI(f.directory, "init", "core", "--yes")
	if code != exitFailure || out != "" {
		t.Fatalf("second initialization must fail: %d %q", code, out)
	}
	refs, err := f.repository.Run(ctx, "ls-remote", "--refs", "--", "../distribution.git")
	if err != nil || refs != want+"\trefs/heads/main" {
		t.Fatalf("unexpected remote references: %q, %v", refs, err)
	}
	if after, err := f.repository.Head(ctx); err != nil || after != head {
		t.Fatalf("local HEAD changed: %q, %v", after, err)
	}
}

// TestInitRequiresConsent ensures automation cannot publish by accident.
func TestInitRequiresConsent(t *testing.T) {
	t.Parallel()

	f := newInitializationFixture(t)
	for _, args := range [][]string{
		{"init", "core"},
		{"init", "core", "--json"},
		{"init", "core", "--yes", "--dry-run"},
		{"init", "core", "--yes", "--yes"},
	} {
		code, out, diag := runCLI(f.directory, args...)
		if code != exitInvalidUsage || out != "" || diag == "" {
			t.Fatalf("%v: %d %q %q", args, code, out, diag)
		}
	}
	if empty, err := f.repository.IsRemoteEmpty(context.Background(), "../distribution.git"); err != nil || !empty {
		t.Fatalf("unexpected remote state: empty=%t err=%v", empty, err)
	}
}

// TestInitRejectsChangedSource checks the guard used after confirmation.
func TestInitRejectsChangedSource(t *testing.T) {
	t.Parallel()

	f := newInitializationFixture(t)
	var out, diag strings.Builder
	cmd := newPackageCommand(display{}, f.directory, "core", &out, &diag, options{yes: true})
	ctx := context.Background()
	if cmd.loadPackage(ctx) != exitSuccess || cmd.extractPackage(ctx) != exitSuccess ||
		cmd.inspectPackage(ctx) != exitSuccess {
		t.Fatal(diag.String())
	}
	f.commitPackage("Changed after preview", "Change package")
	if cmd.publishInitialization(ctx) != exitFailure || out.Len() != 0 {
		t.Fatal("stale snapshot accepted")
	}
	if empty, err := f.repository.IsRemoteEmpty(ctx, "../distribution.git"); err != nil || !empty {
		t.Fatalf("unexpected remote state: empty=%t err=%v", empty, err)
	}
}
