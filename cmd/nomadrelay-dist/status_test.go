package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

func TestRunStatusReportsMissingConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "nomadrelay-dist.json") {
		t.Fatalf("expected configuration path in stderr, got %q", stderr)
	}
}

func TestRunStatusReportsInvalidConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())

	writeConfigurationFile(t, `{"packages":}`)

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "nomadrelay-dist.json") {
		t.Fatalf("expected configuration path, got %q", stderr)
	}

	if !strings.Contains(stderr, "invalid character") {
		t.Fatalf("expected JSON syntax error, got %q", stderr)
	}
}

func TestRunStatusReportsUnknownPackage(t *testing.T) {
	t.Chdir(t.TempDir())

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, input)

	exitCode, stdout, stderr := runCLI("status", "unknown")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "package not found") {
		t.Fatalf("expected package lookup error, got %q", stderr)
	}

	if !strings.Contains(stderr, `"unknown"`) {
		t.Fatalf("expected package name in error, got %q", stderr)
	}
}

func TestRunStatusReportsExtractionFailureOutsideGitRepository(t *testing.T) {
	t.Chdir(t.TempDir())

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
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

	if !strings.Contains(stderr, `extract package "core"`) {
		t.Fatalf("expected package extraction error, got %q", stderr)
	}
}

func TestRunStatusReportsUpToDate(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "monorepo")

	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatalf("unable to create monorepo directory: %v", err)
	}

	t.Chdir(directory)

	ctx := context.Background()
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

	extractedCommit, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to extract package: %v", err)
	}

	_, err = repository.Run(
		ctx,
		"init",
		"--bare",
		"--initial-branch=main",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to initialize distribution repository: %v", err)
	}

	_, err = repository.Run(
		ctx,
		"push",
		"../distribution.git",
		extractedCommit+":refs/heads/main",
	)
	if err != nil {
		t.Fatalf("unable to populate distribution repository: %v", err)
	}

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, input)

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: up to date\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}
