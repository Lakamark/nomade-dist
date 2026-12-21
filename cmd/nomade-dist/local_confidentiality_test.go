package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalCommandsProtectGitDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)

	f.commitPackage("Initial version", "Initial commit")
	f.writeConfiguration()

	const marker = "dt27-private-local"

	t.Setenv(
		"GIT_DIR",
		filepath.Join(t.TempDir(), marker),
	)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "discard plain",
			args: []string{"discard", "core", "--plain"},
		},
		{
			name: "discard JSON",
			args: []string{"discard", "core", "--json"},
		},
		{
			name: "doctor plain",
			args: []string{"doctor", "--plain"},
		},
		{
			name: "doctor JSON",
			args: []string{"doctor", "--json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(
				f.directory,
				tt.args...,
			)

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			if strings.Contains(stdout, marker) {
				t.Error("sensitive Git diagnostic exposed in stdout")
			}

			if strings.Contains(stderr, marker) {
				t.Error("sensitive Git diagnostic exposed in stderr")
			}

			if strings.TrimSpace(stdout+stderr) == "" {
				t.Error("expected a diagnostic")
			}
		})
	}
}
