package cli

import "testing"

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
			expected: genericUsage,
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

			const expected = helpMessage + "\n"

			if stdout != expected {
				t.Errorf("expected stdout %q, got %q", expected, stdout)
			}

			if stderr != "" {
				t.Errorf("expected empty stderr, got %q", stderr)
			}
		})
	}
}
