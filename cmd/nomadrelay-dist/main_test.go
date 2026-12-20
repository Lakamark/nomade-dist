package main

import "testing"

func TestRunRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "missing arguments",
			args: []string{},
		},
		{
			name: "missing package",
			args: []string{"status"},
		},
		{
			name: "unknown command",
			args: []string{"unknown", "core"},
		},
		{
			name: "extra arguments",
			args: []string{"status", "core", "unexpected"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exitCode, stdout, stderr := runCLI(t.TempDir(), tt.args...)

			if exitCode != 2 {
				t.Errorf("expected exit code 2, got %d", exitCode)
			}

			const expected = "Usage: nomadrelay-dist <command> <package>\n"

			if stderr != expected {
				t.Errorf("expected stderr %q, got %q", expected, stderr)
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

			const expected = "Usage: nomadrelay-dist <command> <package>\n"

			if stdout != expected {
				t.Errorf("expected stdout %q, got %q", expected, stdout)
			}

			if stderr != "" {
				t.Errorf("expected empty stderr, got %q", stderr)
			}
		})
	}
}
