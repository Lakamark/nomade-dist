package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestStatusProtectsGitDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)

	f.commitPackage("Initial version", "Initial commit")

	const marker = "dt27-private-marker"

	writeConfigurationFile(t, f.directory, `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../dt27-private-marker.git",
				"branch": "main"
			}
		}
	}`)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "single package",
			args: []string{"status", "core"},
		},
		{
			name: "single package JSON",
			args: []string{"status", "core", "--json"},
		},
		{
			name: "all packages",
			args: []string{"status", "--all"},
		},
		{
			name: "all packages JSON",
			args: []string{"status", "--all", "--json"},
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

			if strings.TrimSpace(stderr) == "" {
				t.Error("expected a diagnostic for the failed inspection")
			}

			if tt.name == "all packages JSON" {
				var rows []item

				if err := json.Unmarshal([]byte(stdout), &rows); err != nil {
					t.Fatalf("invalid JSON output: %v", err)
				}

				if len(rows) != 1 {
					t.Fatalf("expected one result, got %d", len(rows))
				}

				if rows[0].Status != "failed" {
					t.Errorf("expected failed status")
				}

				if rows[0].Error == "" {
					t.Error("expected a safe error message")
				}
			}
		})
	}
}

func TestStatusProtectsExtractionDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)

	f.commitPackage("Initial version", "Initial commit")
	f.writeConfiguration()

	const marker = "dt27-private-extraction"

	t.Setenv(
		"GIT_DIR",
		filepath.Join(t.TempDir(), marker),
	)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "plain output",
			args: []string{"status", "core", "--plain"},
		},
		{
			name: "JSON output",
			args: []string{"status", "core", "--json"},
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
				t.Error("sensitive extraction diagnostic exposed in stdout")
			}

			if strings.Contains(stderr, marker) {
				t.Error("sensitive extraction diagnostic exposed in stderr")
			}

			if !strings.Contains(stderr, `extract package "core"`) {
				t.Error("expected package extraction diagnostic")
			}
		})
	}
}

func TestStatusProtectsHeadDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)

	f.commitPackage("Initial version", "Initial commit")
	f.writeConfiguration()

	const marker = "dt27-private-head"

	t.Setenv(
		"GIT_DIR",
		filepath.Join(t.TempDir(), marker),
	)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "plain output",
			args: []string{"status", "--all", "--plain"},
		},
		{
			name: "JSON output",
			args: []string{"status", "--all", "--json"},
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

			if stdout != "" {
				t.Error("expected empty stdout")
			}

			if strings.Contains(stderr, marker) {
				t.Error("sensitive HEAD diagnostic exposed in stderr")
			}

			if strings.TrimSpace(stderr) == "" {
				t.Error("expected a safe HEAD diagnostic")
			}
		})
	}
}

func TestStatusProtectsConfigurationPaths(t *testing.T) {
	const marker = "dt31-private-directory"

	directory := filepath.Join(t.TempDir(), marker)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "plain output",
			args: []string{"status", "core", "--plain"},
		},
		{
			name: "JSON output",
			args: []string{"status", "core", "--json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(directory, tt.args...)

			if code != exitFailure {
				t.Fatalf("expected exit failure, got %d", code)
			}

			if stdout != "" {
				t.Fatal("unexpected configuration output")
			}

			if strings.Contains(stderr, marker) {
				t.Fatal("private configuration path exposed")
			}

			if !strings.Contains(stderr, configurationFile) {
				t.Fatal("expected public configuration filename")
			}
		})
	}
}
