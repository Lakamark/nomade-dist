package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

// TestVersionWithoutRepository verifies that version reporting
// does not require a Git repository or package configuration.
func TestVersionWithoutRepository(t *testing.T) {
	t.Parallel()

	code, stdout, stderr := runCLI(
		t.TempDir(),
		"--version",
	)

	if code != exitSuccess {
		t.Fatalf("expected exit code %d, got %d", exitSuccess, code)
	}

	const expected = "NomadeDist dev\n"

	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}

	if stderr != "" {
		t.Errorf("unexpected diagnostics: %q", stderr)
	}
}

// TestVersionRejectsAdditionalArguments ensures that version
// reporting remains a standalone global option.
func TestVersionRejectsAdditionalArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{"package name", []string{"--version", "core"}},
		{"JSON output", []string{"--version", "--json"}},
		{"duplicate flag", []string{"--version", "--version"}},
		{"help flag", []string{"--version", "--help"}},
		{"verbose flag", []string{"--version", "--verbose"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(
				t.TempDir(),
				tt.args...,
			)

			if code != exitInvalidUsage {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitInvalidUsage,
					code,
				)
			}

			if stdout != "" {
				t.Errorf("unexpected output: %q", stdout)
			}

			if stderr != usageMessage+"\n" {
				t.Errorf("unexpected diagnostic: %q", stderr)
			}
		})
	}
}

// TestVersionReportsWriteFailure verifies that output failures
// return a safe diagnostic without exposing underlying errors.
func TestVersionReportsWriteFailure(t *testing.T) {
	t.Parallel()

	stdout := failingOutputWriter{
		err: errors.New("private-version-output-error"),
	}

	var stderr bytes.Buffer

	code := run(
		context.Background(),
		t.TempDir(),
		[]string{"--version"},
		stdout,
		&stderr,
	)

	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const expected = "unable to write version\n"

	if stderr.String() != expected {
		t.Errorf(
			"expected diagnostic %q, got %q",
			expected,
			stderr.String(),
		)
	}
}
