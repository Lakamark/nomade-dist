package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInventoryProtectsGitDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)
	f.writeConfiguration()

	const marker = "dt27-private-inventory"
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), marker))

	for _, format := range []string{"--plain", "--json"} {
		t.Run(format, func(t *testing.T) {
			code, stdout, stderr := runCLI(f.directory, "list", format)

			if code != exitFailure {
				t.Fatalf("expected exit %d, got %d", exitFailure, code)
			}
			if stdout != "" {
				t.Error("expected empty stdout on inventory failure")
			}
			if strings.Contains(stderr, marker) {
				t.Error("private Git path exposed in stderr")
			}
			if !strings.HasPrefix(stderr, "read inventory: ") {
				t.Error("expected a public inventory diagnostic")
			}
		})
	}
}

func TestInventoryProtectsConfigurationPaths(t *testing.T) {
	const marker = "dt27-private-configuration"
	dir := filepath.Join(t.TempDir(), marker)

	for _, args := range [][]string{{"list"}, {"status", "--all", "--json"}} {
		t.Run(args[0], func(t *testing.T) {
			code, stdout, stderr := runCLI(dir, args...)
			if code != exitFailure || stdout != "" {
				t.Fatal("expected configuration failure without output")
			}
			if stderr != "unable to load "+configurationFile+"\n" {
				t.Error("expected only the public configuration filename")
			}
		})
	}
}
