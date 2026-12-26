package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// newInitializationFixture creates a monorepo containing a
// committed package and an empty bare distribution repository.
//
// All Git operations remain inside temporary test directories.
func newInitializationFixture(t *testing.T) *statusFixture {
	t.Helper()

	f := newStatusFixture(t)

	f.commitPackage("Initial package content", "Initial package")

	_, err := f.repository.Run(
		context.Background(),
		"init",
		"--bare",
		"--initial-branch=main",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to create empty distribution: %v", err)
	}

	f.writeConfiguration()

	return f
}

// TestInitDryRunPreviewsInitialDistribution verifies that
// initialization can be previewed without publishing a branch
// or changing the current local branch.
func TestInitDryRunPreviewsInitialDistribution(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	f := newInitializationFixture(t)

	expectedCommit := f.extractPackage()

	initialBranch, err := f.repository.Run(
		ctx,
		"branch",
		"--show-current",
	)
	if err != nil {
		t.Fatalf("unable to determine initial branch: %v", err)
	}

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitSuccess {
		t.Errorf(
			"expected successful dry run, got exit code %d: %s",
			code,
			stderr,
		)
	}

	for _, expected := range []string{
		"Dry run",
		"no push",
		"initialize",
		"core",
		"main",
		expectedCommit[:7],
	} {
		if !strings.Contains(stdout, expected) {
			t.Errorf(
				"missing expected content %q in %q",
				expected,
				stdout,
			)
		}
	}

	if stderr != "" {
		t.Errorf("unexpected diagnostics: %q", stderr)
	}

	empty, err := f.repository.IsRemoteEmpty(
		ctx,
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to inspect remote after dry run: %v", err)
	}

	if !empty {
		t.Fatal("dry run must not publish any remote references")
	}

	currentBranch, err := f.repository.Run(
		ctx,
		"branch",
		"--show-current",
	)
	if err != nil {
		t.Fatalf("unable to determine current branch: %v", err)
	}

	if currentBranch != initialBranch {
		t.Errorf(
			"local branch changed from %q to %q",
			initialBranch,
			currentBranch,
		)
	}
}

// TestInitDryRunRejectsInitializedRepository verifies that
// initialization refuses an existing distribution and preserves
// its remote commit.
func TestInitDryRunRejectsInitializedRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	f := newStatusFixture(t)
	f.commitPackage("Initial content", "Initial commit")

	initial := f.extractPackage()

	f.createDistribution(initial)
	f.writeConfiguration()

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "empty remote repository") {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}

	actual, err := f.repository.FetchBranch(
		ctx,
		"../distribution.git",
		"main",
	)
	if err != nil {
		t.Fatalf("unable to verify remote branch: %v", err)
	}

	if actual != initial {
		t.Fatalf(
			"remote commit changed: expected %s, got %s",
			initial,
			actual,
		)
	}
}

// TestInitDryRunRejectsTagOnlyRepository verifies that the
// absence of branches does not authorize initialization when
// other remote references already exist.
func TestInitDryRunRejectsTagOnlyRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	f := newInitializationFixture(t)
	commit := f.extractPackage()

	// Populate only the temporary remote repository.
	_, err := f.repository.Run(
		ctx,
		"push",
		"../distribution.git",
		commit+":refs/tags/v1.0.0",
	)
	if err != nil {
		t.Fatalf("unable to create remote tag: %v", err)
	}

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}

	if stderr == "" {
		t.Error("expected initialization diagnostic")
	}

	branches, err := f.repository.Run(
		ctx,
		"ls-remote",
		"--heads",
		"--",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to inspect remote branches: %v", err)
	}

	if branches != "" {
		t.Fatalf("unexpected remote branches: %q", branches)
	}

	tags, err := f.repository.Run(
		ctx,
		"ls-remote",
		"--tags",
		"--",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to inspect remote tags: %v", err)
	}

	if !strings.Contains(tags, commit+"\trefs/tags/v1.0.0") {
		t.Fatalf("original tag was not preserved: %q", tags)
	}
}

// TestInitDryRunRejectsMissingRepository verifies that an
// inaccessible destination is never treated as an empty remote.
func TestInitDryRunRejectsMissingRepository(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial content", "Initial commit")
	f.writeConfiguration()

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}

	if stderr == "" {
		t.Error("expected remote inspection diagnostic")
	}

	if strings.Contains(stdout, "would initialize") {
		t.Error("an inaccessible repository must not be initialized")
	}
}

// TestInitRejectsInvalidArguments verifies that invalid
// initialization requests are rejected before Git operations.
func TestInitRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "missing package",
			args: []string{"init", "--dry-run"},
		},
		{
			name: "multiple packages",
			args: []string{"init", "core", "toolkit", "--dry-run"},
		},
		{
			name: "all packages",
			args: []string{"init", "--all", "--dry-run"},
		},
		{
			name: "duplicate dry run",
			args: []string{"init", "core", "--dry-run", "--dry-run"},
		},
		{
			name: "conflicting confirmation",
			args: []string{"init", "core", "--dry-run", "--yes"},
		},
		{
			name: "force option",
			args: []string{"init", "core", "--dry-run", "--force"},
		},
		{
			name: "unknown option",
			args: []string{"init", "core", "--dry-run", "--unknown"},
		},
		{
			name: "conflicting output formats",
			args: []string{"init", "core", "--dry-run", "--json", "--plain"},
		},
		{
			name: "pretty without JSON",
			args: []string{"init", "core", "--dry-run", "--pretty"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(
				t.TempDir(),
				tt.args...,
			)

			if code != exitInvalidUsage {
				t.Errorf(
					"expected invalid usage, got %d: %q",
					code,
					stderr,
				)
			}

			if stdout != "" {
				t.Errorf("expected empty stdout, got %q", stdout)
			}

			if stderr == "" {
				t.Error("expected an argument diagnostic")
			}
		})
	}
}

// TestInitDryRunJSONFormatting verifies the initialization
// preview contract across compact and pretty JSON formats.
//
// A dry run must identify the extracted package commit without
// publishing any remote references.
func TestInitDryRunJSONFormatting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		args   []string
		pretty bool
	}{
		{
			name: "compact JSON",
			args: []string{
				"init", "core", "--dry-run", "--json",
			},
		},
		{
			name: "pretty JSON",
			args: []string{
				"init", "core", "--dry-run", "--json", "--pretty",
			},
			pretty: true,
		},
		{
			name: "pretty JSON with reversed flags",
			args: []string{
				"init", "core", "--dry-run", "--pretty", "--json",
			},
			pretty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newInitializationFixture(t)
			expectedCommit := f.extractPackage()

			code, stdout, stderr := runCLI(
				f.directory,
				tt.args...,
			)

			if code != exitSuccess {
				t.Fatalf(
					"expected successful dry run, got %d: %s",
					code,
					stderr,
				)
			}

			if stderr != "" {
				t.Errorf("unexpected diagnostics: %q", stderr)
			}

			if strings.Contains(stdout, "\x1b") {
				t.Error("JSON output must not contain ANSI escape sequences")
			}

			var result report

			if err := json.Unmarshal([]byte(stdout), &result); err != nil {
				t.Fatalf("invalid JSON output: %v", err)
			}

			expected := report{
				Package: "core",
				Source:  "packages/core",
				Branch:  "main",
				Status:  "not initialized",
				Local:   expectedCommit,
				Target:  "",
				Cached:  result.Cached,
				Ahead:   0,
				Behind:  0,
				DryRun:  true,
				Pushed:  false,
			}

			assertJSONFormatting(
				t,
				stdout,
				expected,
				tt.pretty,
			)

			empty, err := f.repository.IsRemoteEmpty(
				context.Background(),
				"../distribution.git",
			)
			if err != nil {
				t.Fatalf("unable to inspect remote: %v", err)
			}

			if !empty {
				t.Fatal("JSON dry run must not publish references")
			}
		})
	}
}

// TestInitDryRunJSONRejectsInitializedRepository verifies that
// failed initialization previews never emit a success report.
func TestInitDryRunJSONRejectsInitializedRepository(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial content", "Initial commit")
	f.createDistribution(f.extractPackage())
	f.writeConfiguration()

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
		"--json",
		"--pretty",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("expected empty JSON output, got %q", stdout)
	}

	if !strings.Contains(stderr, "empty remote repository") {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}
}
