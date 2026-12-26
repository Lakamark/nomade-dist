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
	if cmd.publishInitialization(ctx, nil) != exitFailure || out.Len() != 0 {
		t.Fatal("stale snapshot accepted")
	}
	if empty, err := f.repository.IsRemoteEmpty(ctx, "../distribution.git"); err != nil || !empty {
		t.Fatalf("unexpected remote state: empty=%t err=%v", empty, err)
	}
}

// TestInitInteractiveConsent exercises the real consent reader without
// replacing process-wide stdin or relying on an interactive terminal.
func TestInitInteractiveConsent(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		input string
		want  int
	}{
		{"decline", "no\n", exitFailure},
		{"end of input", "", exitFailure},
		{"confirm", "yes\n", exitSuccess},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newInitializationFixture(t)
			var out, diag strings.Builder
			cmd := newPackageCommand(display{}, f.directory, "core", &out, &diag, options{})
			ctx := context.Background()
			if cmd.loadPackage(ctx) != exitSuccess || cmd.extractPackage(ctx) != exitSuccess ||
				cmd.inspectPackage(ctx) != exitSuccess {
				t.Fatal(diag.String())
			}
			code := cmd.publishInitialization(ctx, strings.NewReader(tt.input))
			if code != tt.want || !strings.Contains(diag.String(), "Type yes") ||
				!strings.Contains(diag.String(), cmd.snapshot.Commit) {
				t.Fatalf("unexpected result: %d %q", code, diag.String())
			}
			empty, err := f.repository.IsRemoteEmpty(ctx, "../distribution.git")
			if err != nil || empty != (tt.want == exitFailure) {
				t.Fatalf("unexpected remote state: empty=%t err=%v", empty, err)
			}
			if tt.want == exitFailure && out.Len() != 0 {
				t.Fatalf("unexpected report: %q", out.String())
			}
			if tt.want == exitSuccess && !strings.Contains(out.String(), cmd.snapshot.Commit) {
				t.Fatalf("missing verified commit: %q", out.String())
			}
		})
	}
}
