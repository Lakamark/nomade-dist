package cli

import (
	"strings"
	"testing"
)

// TestParseOptionsRejectsInvalidArguments verifies that invalid
// argument combinations are rejected.
func TestParseOptionsRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		args      []string
		needsName bool
	}{
		{
			name:      "missing package",
			needsName: true,
		},
		{
			name:      "empty package",
			args:      []string{""},
			needsName: true,
		},
		{
			name:      "multiple packages",
			args:      []string{"core", "logger"},
			needsName: true,
		},
		{
			name:      "unknown flag",
			args:      []string{"--unknown", "core"},
			needsName: true,
		},
		{
			name:      "conflicting output formats",
			args:      []string{"--json", "--plain", "core"},
			needsName: true,
		},
		{
			name:      "duplicate dry run",
			args:      []string{"--dry-run", "core", "--dry-run"},
			needsName: true,
		},
		{
			name:      "unexpected package",
			args:      []string{"core"},
			needsName: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, ok := parseOptions(tt.args, tt.needsName)

			if ok {
				t.Fatalf("unexpectedly accepted %q", tt.args)
			}
		})
	}
}

// TestParseOptionsAcceptsValidArguments verifies package names,
// supported flags and default option values.
func TestParseOptionsAcceptsValidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		args      []string
		needsName bool
		wantName  string
		wantOpts  options
	}{
		{
			name:      "package without flags",
			args:      []string{"core"},
			needsName: true,
			wantName:  "core",
		},
		{
			name:      "plain output",
			args:      []string{"--plain", "core"},
			needsName: true,
			wantName:  "core",
			wantOpts:  options{plain: true},
		},
		{
			name:      "JSON output",
			args:      []string{"core", "--json"},
			needsName: true,
			wantName:  "core",
			wantOpts:  options{json: true},
		},
		{
			name:      "verbose output without colors",
			args:      []string{"--verbose", "core", "--no-color"},
			needsName: true,
			wantName:  "core",
			wantOpts: options{
				verbose: true,
				noColor: true,
			},
		},
		{
			name:      "dry run with JSON output",
			args:      []string{"--dry-run", "core", "--json"},
			needsName: true,
			wantName:  "core",
			wantOpts: options{
				dryRun: true,
				json:   true,
			},
		},
		{
			name:      "command without package",
			needsName: false,
		},
		{
			name:      "command without package with JSON output",
			args:      []string{"--json"},
			needsName: false,
			wantOpts:  options{json: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			name, opts, ok := parseOptions(
				tt.args,
				tt.needsName,
			)

			if !ok {
				t.Fatalf("unexpected rejection of %q", tt.args)
			}

			if name != tt.wantName {
				t.Fatalf(
					"expected package %q, got %q",
					tt.wantName,
					name,
				)
			}

			if opts != tt.wantOpts {
				t.Fatalf(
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
