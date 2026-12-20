package main

import (
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

func TestRunStatusReportsRemoteInspectionFailure(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)

	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	testutil.StageFile(
		t,
		repository,
		directory,
		"packages/core/core.txt",
		"Core content",
	)

	testutil.CreateCommit(t, repository, "Add core package")

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "./missing-repository.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, input)

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, `inspect package "core"`) {
		t.Fatalf("expected remote inspection error, got %q", stderr)
	}
}
