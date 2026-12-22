package cli

import (
	"strings"
	"testing"
)

// TestCLIRejectsInvalidArguments verifies that invalid arguments
// produce a usage error without writing to stdout.
func TestCLIRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "missing package",
			args: []string{"status"},
		},
		{
			name: "empty package",
			args: []string{"status", ""},
		},
		{
			name: "multiple packages",
			args: []string{"status", "core", "logger"},
		},
		{
			name: "unknown flag",
			args: []string{"status", "--unknown", "core"},
		},
		{
			name: "conflicting output formats",
			args: []string{"status", "--json", "--plain", "core"},
		},
		{
			name: "duplicate dry run",
			args: []string{"publish", "--dry-run", "core", "--dry-run"},
		},
		{
			name: "unexpected package",
			args: []string{"list", "core"},
		},
		{
			name: "package combined with all",
			args: []string{"status", "core", "--all"},
		},
		{
			name: "dry run combined with confirmation",
			args: []string{"publish", "core", "--dry-run", "--yes"},
		},
		{
			name: "unknown flag after package",
			args: []string{"status", "core", "--unknown"},
		},
		{
			name: "conflicting output formats reversed",
			args: []string{"status", "--plain", "--json", "core"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %q", stdout)
			}

			if strings.TrimSpace(stderr) == "" {
				t.Error("expected a usage diagnostic")
			}
		})
	}
}

// TestParseCommandAcceptsValidArguments verifies package selection,
// supported flags and command-specific option values.
func TestParseCommandAcceptsValidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		command  string
		args     []string
		wantName string
		wantOpts options
	}{
		{
			name:     "package without flags",
			command:  "status",
			args:     []string{"core"},
			wantName: "core",
		},
		{
			name:     "plain output",
			command:  "status",
			args:     []string{"--plain", "core"},
			wantName: "core",
			wantOpts: options{plain: true},
		},
		{
			name:     "JSON output",
			command:  "status",
			args:     []string{"core", "--json"},
			wantName: "core",
			wantOpts: options{json: true},
		},
		{
			name:     "verbose output without colors",
			command:  "status",
			args:     []string{"--verbose", "core", "--no-color"},
			wantName: "core",
			wantOpts: options{
				verbose: true,
				noColor: true,
			},
		},
		{
			name:     "dry run with JSON output",
			command:  "publish",
			args:     []string{"--dry-run", "core", "--json"},
			wantName: "core",
			wantOpts: options{
				publish: true,
				dryRun:  true,
				json:    true,
			},
		},
		{
			name:    "list without package",
			command: "list",
		},
		{
			name:     "doctor with JSON output",
			command:  "doctor",
			args:     []string{"--json"},
			wantOpts: options{json: true},
		},
		{
			name:     "all packages",
			command:  "status",
			args:     []string{"--all"},
			wantOpts: options{all: true},
		},
		{
			name:     "prepare package",
			command:  "prepare",
			args:     []string{"core"},
			wantName: "core",
			wantOpts: options{prepare: true},
		},
		{
			name:     "publish with confirmation",
			command:  "publish",
			args:     []string{"core", "--yes"},
			wantName: "core",
			wantOpts: options{
				publish: true,
				yes:     true,
			},
		},
		{
			name:     "discard package",
			command:  "discard",
			args:     []string{"core"},
			wantName: "core",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			name, opts, failure := parseCommand(tt.command, tt.args)

			if failure != nil {
				t.Fatalf(
					"unexpectedly rejected arguments with error kind %d",
					failure.kind,
				)
			}

			if name != tt.wantName {
				t.Errorf("expected package %q, got %q", tt.wantName, name)
			}

			if opts != tt.wantOpts {
				t.Errorf(
					"expected options %+v, got %+v",
					tt.wantOpts,
					opts,
				)
			}
		})
	}
}

// TestStatusHelp verifies that the status command exposes
// its supported output options.
func TestStatusHelp(t *testing.T) {
	t.Parallel()

	code, stdout, stderr := runCLI(
		t.TempDir(),
		"status",
		"--help",
	)

	if code != exitSuccess {
		t.Fatalf("unexpected exit code: %d", code)
	}

	if stderr != "" {
		t.Fatalf("unexpected diagnostic: %q", stderr)
	}

	for _, flag := range []string{
		"--plain",
		"--json",
		"--no-color",
		"--verbose",
	} {
		if !strings.Contains(stdout, flag) {
			t.Errorf("missing help option %q", flag)
		}
	}
}

// TestCommandsRejectMissingPackage verifies that package commands
// report actionable diagnostics when no package is provided.
func TestCommandsRejectMissingPackage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		command  string
		expected string
	}{
		{
			command:  "status",
			expected: "Missing package name. Run nomade-dist status --help.",
		},
		{
			command:  "prepare",
			expected: "Missing package name. Run nomade-dist prepare --help.",
		},
		{
			command:  "publish",
			expected: "Missing package name. Run nomade-dist publish --help.",
		},
		{
			command:  "discard",
			expected: "Missing package name. Run nomade-dist discard --help.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(
				t.TempDir(),
				tt.command,
			)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %q", stdout)
			}

			if strings.TrimSpace(stderr) != tt.expected {
				t.Errorf(
					"expected diagnostic %q, got %q",
					tt.expected,
					stderr,
				)
			}
		})
	}
}

// TestCommandsRejectMissingPackageWithFlags verifies that valid
// options do not hide a missing package diagnostic.
func TestCommandsRejectMissingPackageWithFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "status with JSON",
			args:     []string{"status", "--json"},
			expected: "Missing package name. Run nomade-dist status --help.",
		},
		{
			name:     "prepare with verbose",
			args:     []string{"prepare", "--verbose"},
			expected: "Missing package name. Run nomade-dist prepare --help.",
		},
		{
			name:     "publish with dry run",
			args:     []string{"publish", "--dry-run"},
			expected: "Missing package name. Run nomade-dist publish --help.",
		},
		{
			name:     "discard with plain output",
			args:     []string{"discard", "--plain"},
			expected: "Missing package name. Run nomade-dist discard --help.",
		},
		{
			name:     "status with multiple valid flags",
			args:     []string{"status", "--json", "--no-color"},
			expected: "Missing package name. Run nomade-dist status --help.",
		},
		{
			name:     "status with verbose",
			args:     []string{"status", "--verbose"},
			expected: "Missing package name. Run nomade-dist status --help.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %q", stdout)
			}

			if strings.TrimSpace(stderr) != tt.expected {
				t.Errorf(
					"expected diagnostic %q, got %q",
					tt.expected,
					stderr,
				)
			}
		})
	}
}

// TestUnknownOptionDiagnostics verifies that unknown options produce
// actionable diagnostics without exposing sensitive argument values.
func TestUnknownOptionDiagnostics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "unknown option after package",
			args:     []string{"status", "core", "--invalid"},
			expected: `Unknown option "--invalid". Run nomade-dist status --help.`,
		},
		{
			name:     "unknown option before package",
			args:     []string{"prepare", "--unknown", "core"},
			expected: `Unknown option "--unknown". Run nomade-dist prepare --help.`,
		},
		{
			name:     "unknown option without package",
			args:     []string{"status", "--invalid"},
			expected: `Unknown option "--invalid". Run nomade-dist status --help.`,
		},
		{
			name:     "unknown option for list",
			args:     []string{"list", "--invalid"},
			expected: `Unknown option "--invalid". Run nomade-dist list --help.`,
		},
		{
			name:     "unknown option for doctor",
			args:     []string{"doctor", "--invalid"},
			expected: `Unknown option "--invalid". Run nomade-dist doctor --help.`,
		},
		{
			name:     "option containing credentials",
			args:     []string{"status", "core", "--token=FAKE_SECRET"},
			expected: "Unknown option. Run nomade-dist status --help.",
		},
		{
			name:     "option containing newline",
			args:     []string{"status", "core", "--invalid\nFAKE_SECRET"},
			expected: "Unknown option. Run nomade-dist status --help.",
		},
		{
			name:     "option containing terminal escape",
			args:     []string{"status", "core", "--invalid\x1b[31m"},
			expected: "Unknown option. Run nomade-dist status --help.",
		},
		{
			name:     "excessively long option",
			args:     []string{"status", "core", "--" + strings.Repeat("a", 33)},
			expected: "Unknown option. Run nomade-dist status --help.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Error("unexpected stdout")
			}

			if strings.TrimSpace(stderr) != tt.expected {
				t.Errorf("expected diagnostic %q", tt.expected)
			}
		})
	}
}

// TestConflictingOptionDiagnostics verifies that incompatible
// arguments produce consistent, actionable diagnostics.
func TestConflictingOptionDiagnostics(t *testing.T) {
	t.Parallel()

	const (
		outputConflict    = "Options --json and --plain cannot be used together."
		publishConflict   = "Options --dry-run and --yes cannot be used together."
		selectionConflict = "A package name cannot be combined with --all."
	)

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "JSON and plain",
			args:     []string{"status", "core", "--json", "--plain"},
			expected: outputConflict,
		},
		{
			name:     "plain and JSON",
			args:     []string{"status", "--plain", "--json", "core"},
			expected: outputConflict,
		},
		{
			name:     "list with conflicting formats",
			args:     []string{"list", "--json", "--plain"},
			expected: outputConflict,
		},
		{
			name:     "doctor with conflicting formats",
			args:     []string{"doctor", "--plain", "--json"},
			expected: outputConflict,
		},
		{
			name:     "dry run and confirmation",
			args:     []string{"publish", "core", "--dry-run", "--yes"},
			expected: publishConflict,
		},
		{
			name:     "confirmation and dry run",
			args:     []string{"publish", "--yes", "--dry-run", "core"},
			expected: publishConflict,
		},
		{
			name:     "package before all",
			args:     []string{"status", "core", "--all"},
			expected: selectionConflict,
		},
		{
			name:     "package after all",
			args:     []string{"status", "--all", "core"},
			expected: selectionConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %q", stdout)
			}

			if strings.TrimSpace(stderr) != tt.expected {
				t.Errorf(
					"expected diagnostic %q, got %q",
					tt.expected,
					stderr,
				)
			}
		})
	}
}
