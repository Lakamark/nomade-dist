package main

import (
	"bytes"
	"testing"
)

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
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			exitCode := run(tt.args, &stdout, &stderr)

			if exitCode != 2 {
				t.Errorf("expected exit code 2, got %d", exitCode)
			}

			expected := "Usage: nomadrelay-dist <command> <package>\n"

			if stderr.String() != expected {
				t.Errorf("expected stderr %q, got %q", expected, stderr.String())
			}

			if stdout.Len() != 0 {
				t.Errorf("expected empty stdout, got %q", stdout.String())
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
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			exitCode := run(tt.args, &stdout, &stderr)

			if exitCode != 0 {
				t.Errorf("expected exit code 0, got %d", exitCode)
			}

			expected := "Usage: nomadrelay-dist <command> <package>\n"

			if stdout.String() != expected {
				t.Errorf("expected stdout %q, got %q", expected, stdout.String())
			}

			if stderr.Len() != 0 {
				t.Errorf("expected empty stderr, got %q", stderr.String())
			}
		})
	}
}
