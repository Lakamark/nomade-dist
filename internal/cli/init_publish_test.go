package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/testutil"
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

// TestInitPreservesOtherPackagePreparation verifies that initializing
// a second package preserves both the prepared commit and metadata
// references of an existing package.
//
// All repositories and remote operations are isolated within
// temporary test directories.
func TestInitPreservesOtherPackagePreparation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	f := newStatusFixture(t)

	// Create an existing Core distribution.
	f.commitPackage("Core version 1", "Initial Core package")

	base := f.extractPackage()

	f.createDistribution(base)

	// Create an eligible Core update.
	f.commitPackage("Core version 2", "Update Core package")

	// Add an independent Toolkit package.
	testutil.StageFile(
		t,
		f.repository,
		f.directory,
		"packages/toolkit/toolkit.txt",
		"Toolkit version 1",
	)

	testutil.CreateCommit(
		t,
		f.repository,
		"Initial Toolkit package",
	)

	// Create an empty Toolkit distribution.
	_, err := f.repository.Run(
		ctx,
		"init",
		"--bare",
		"--initial-branch=main",
		"../toolkit.git",
	)

	if err != nil {
		t.Fatalf("create Toolkit distribution: %v", err)
	}

	const configuration = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			},
			"toolkit": {
				"prefix": "packages/toolkit",
				"remote": "../toolkit.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, f.directory, configuration)

	// Prepare Core through the actual CLI workflow.
	code, _, diagnostic := runCLI(
		f.directory,
		"prepare",
		"core",
		"--plain",
	)

	if code != exitSuccess {
		t.Fatalf("prepare Core: %s", diagnostic)
	}

	// Capture both preparation references before initialization.
	before := f.preparationSnapshot("core")

	// Resolve the expected Toolkit history before publication.
	expectedToolkit, err := f.repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		"packages/toolkit",
	)

	if err != nil {
		t.Fatalf("extract Toolkit history: %v", err)
	}

	// Initialize Toolkit without modifying Core.
	code, _, diagnostic = runCLI(
		f.directory,
		"init",
		"toolkit",
		"--yes",
		"--plain",
	)

	if code != exitSuccess {
		t.Fatalf("initialize Toolkit: %s", diagnostic)
	}

	// Verify that both Core preparation references remain identical.
	after := f.preparationSnapshot("core")

	if before != after {
		t.Fatalf(
			"Core preparation changed during Toolkit initialization:\nbefore:\n%s\nafter:\n%s",
			before,
			after,
		)
	}

	// Verify that the existing remote Core branch was untouched.
	coreTip, err := f.repository.FetchBranch(
		ctx,
		"../distribution.git",
		"main",
	)

	if err != nil {
		t.Fatalf("fetch Core distribution: %v", err)
	}

	if coreTip != base {
		t.Fatalf(
			"Core distribution changed: expected %s, got %s",
			base,
			coreTip,
		)
	}

	// Verify that Toolkit received only the expected branch
	// pointing to its extracted package history.
	toolkitRefs, err := f.repository.Run(
		ctx,
		"ls-remote",
		"--refs",
		"--",
		"../toolkit.git",
	)

	if err != nil {
		t.Fatalf("inspect Toolkit distribution: %v", err)
	}

	expectedRefs := expectedToolkit + "\trefs/heads/main"

	if toolkitRefs != expectedRefs {
		t.Fatalf(
			"unexpected Toolkit references:\nexpected: %q\ngot: %q",
			expectedRefs,
			toolkitRefs,
		)
	}
}

// preparationSnapshot returns the exact commit and metadata
// references associated with a prepared package.
//
// Both references must exist before the snapshot can be used
// to verify preparation preservation.
func (f *statusFixture) preparationSnapshot(name string) string {
	f.t.Helper()

	commitRef := git.PreparedNamespace + name
	metadataRef := git.PreparationMetadataNamespace + name

	snapshot, err := f.repository.Run(
		context.Background(),
		"show-ref",
		"--verify",
		commitRef,
		metadataRef,
	)

	if err != nil {
		f.t.Fatalf(
			"read preparation references for %q: %v",
			name,
			err,
		)
	}

	return snapshot
}
