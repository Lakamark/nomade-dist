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

			name, opts, ok := parseCommand(tt.command, tt.args)

			if !ok {
				t.Fatalf("unexpectedly rejected %q", tt.args)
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
