package cli

import (
	"strings"
	"testing"
)

// TestRunRejectsInvalidArguments verifies that invalid invocations
// return the expected usage diagnostic and exit code.
func TestRunRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	const genericUsage = "Usage: nomade-dist <command> <package>\n"

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "missing arguments",
			args:     []string{},
			expected: genericUsage,
		},
		{
			name:     "missing package",
			args:     []string{"status"},
			expected: "Missing package name. Run nomade-dist status --help.\n",
		},
		{
			name:     "unknown command",
			args:     []string{"unknown", "core"},
			expected: "Unknown command \"unknown\". Run nomade-dist --help.\n",
		},
		{
			name:     "extra arguments",
			args:     []string{"status", "core", "unexpected"},
			expected: genericUsage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			exitCode, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if exitCode != exitInvalidUsage {
				t.Errorf(
					"expected exit code %d, got %d",
					exitInvalidUsage,
					exitCode,
				)
			}

			if stderr != tt.expected {
				t.Errorf(
					"expected stderr %q, got %q",
					tt.expected,
					stderr,
				)
			}

			if stdout != "" {
				t.Errorf("expected empty stdout, got %q", stdout)
			}
		})
	}
}

func TestRunDisplaysHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "long help option",
			args: []string{"--help"},
		},
		{
			name: "short help option",
			args: []string{"-h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exitCode, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if exitCode != 0 {
				t.Errorf("expected exit code 0, got %d", exitCode)
			}

			expected := renderHelpPage(version, false) + "\n"

			if stdout != expected {
				t.Errorf("expected stdout %q, got %q", expected, stdout)
			}

			if stderr != "" {
				t.Errorf("expected empty stderr, got %q", stderr)
			}
		})
	}
}

// TestUnknownCommandProtectsSensitiveArguments verifies that
// unsafe command names are not echoed into diagnostics.
func TestUnknownCommandProtectsSensitiveArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		command string
	}{
		{
			name:    "URL with credentials",
			command: "https://user:FAKE_SECRET@example.invalid/repo.git",
		},
		{
			name:    "environment assignment",
			command: "GITHUB_TOKEN=FAKE_SECRET",
		},
		{
			name:    "embedded newline",
			command: "unknown\nFAKE_SECRET",
		},
		{
			name:    "terminal control sequence",
			command: "unknown\x1b[31mFAKE_SECRET",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(t.TempDir(), tt.command)

			if code != exitInvalidUsage {
				t.Fatalf("unexpected exit code: %d", code)
			}

			if stdout != "" {
				t.Error("unexpected stdout")
			}

			const expected = "Unknown command. Run nomade-dist --help.\n"

			if stderr != expected {
				t.Error("expected a sanitized unknown command diagnostic")
			}
		})
	}
}

// TestIsDisplayableCommand verifies the character and length
// restrictions applied to unknown command diagnostics.
func TestIsDisplayableCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		command string
		want    bool
	}{
		{
			name:    "simple command",
			command: "stats",
			want:    true,
		},
		{
			name:    "single character",
			command: "a",
			want:    true,
		},
		{
			name:    "internal hyphen",
			command: "my-command",
			want:    true,
		},
		{
			name:    "maximum length",
			command: strings.Repeat("a", 32),
			want:    true,
		},
		{
			name:    "exceeds maximum length",
			command: strings.Repeat("a", 33),
			want:    false,
		},
		{
			name:    "empty command",
			command: "",
			want:    false,
		},
		{
			name:    "leading hyphen",
			command: "-status",
			want:    false,
		},
		{
			name:    "trailing hyphen",
			command: "status-",
			want:    false,
		},
		{
			name:    "uppercase characters",
			command: "STATUS",
			want:    false,
		},
		{
			name:    "numeric characters",
			command: "status123",
			want:    false,
		},
		{
			name:    "unicode characters",
			command: "statüs",
			want:    false,
		},
		{
			name:    "embedded whitespace",
			command: "my command",
			want:    false,
		},
		{
			name:    "null byte",
			command: "status\x00secret",
			want:    false,
		},
		{
			name:    "terminal escape",
			command: "status\x1b[31m",
			want:    false,
		},
		{
			name:    "credential separator",
			command: "user:password",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isDisplayableCommand(tt.command)

			if got != tt.want {
				t.Errorf("expected %t, got %t", tt.want, got)
			}
		})
	}
}

// TestInvalidOptionUsageDiagnostics verifies that repeated and
// unsupported command-specific options produce precise diagnostics.
func TestInvalidOptionUsageDiagnostics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "duplicate dry run",
			args:     []string{"publish", "core", "--dry-run", "--dry-run"},
			expected: `Option "--dry-run" was specified more than once.`,
		},
		{
			name:     "duplicate confirmation",
			args:     []string{"publish", "--yes", "core", "--yes"},
			expected: `Option "--yes" was specified more than once.`,
		},
		{
			name:     "duplicate all",
			args:     []string{"status", "--all", "--all"},
			expected: `Option "--all" was specified more than once.`,
		},
		{
			name:     "all with prepare",
			args:     []string{"prepare", "core", "--all"},
			expected: `Option "--all" is not supported by prepare.`,
		},
		{
			name:     "all with publish",
			args:     []string{"publish", "core", "--all"},
			expected: `Option "--all" is not supported by publish.`,
		},
		{
			name:     "confirmation with status",
			args:     []string{"status", "core", "--yes"},
			expected: `Option "--yes" is not supported by status.`,
		},
		{
			name:     "confirmation with discard",
			args:     []string{"discard", "core", "--yes"},
			expected: `Option "--yes" is not supported by discard.`,
		},
		{
			name:     "dry run with status",
			args:     []string{"status", "core", "--dry-run"},
			expected: `Option "--dry-run" is not supported by status.`,
		},
		{
			name:     "dry run with prepare",
			args:     []string{"prepare", "core", "--dry-run"},
			expected: `Option "--dry-run" is not supported by prepare.`,
		},
		{
			name:     "dry run with doctor",
			args:     []string{"doctor", "--dry-run"},
			expected: `Option "--dry-run" is not supported by doctor.`,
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
