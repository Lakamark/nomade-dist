package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

// statusFixture manages isolated repositories for CLI integration tests.
type statusFixture struct {
	t          *testing.T
	directory  string
	repository *git.Repository
}

// newStatusFixture creates an isolated monorepo and sets it
// as the current working directory.
func newStatusFixture(t *testing.T) *statusFixture {
	t.Helper()

	root := t.TempDir()
	directory := filepath.Join(root, "monorepo")

	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatalf("unable to create monorepo directory: %v", err)
	}

	t.Chdir(directory)

	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	return &statusFixture{
		t:          t,
		directory:  directory,
		repository: repository,
	}
}

// commitPackage creates a commit containing the package contents.
func (f *statusFixture) commitPackage(content string, message string) {
	f.t.Helper()

	testutil.StageFile(
		f.t,
		f.repository,
		f.directory,
		"packages/core/core.txt",
		content,
	)

	testutil.CreateCommit(f.t, f.repository, message)
}

// extractPackage returns the extracted package commit.
func (f *statusFixture) extractPackage() string {
	f.t.Helper()

	commit, err := f.repository.SplitSubtreeCached(
		context.Background(),
		"HEAD",
		"packages/core",
	)
	if err != nil {
		f.t.Fatalf("unable to extract package: %v", err)
	}

	return commit
}

// createDistribution initializes a bare distribution repository
// and populates its main branch with the supplied commit.
func (f *statusFixture) createDistribution(commit string) {
	f.t.Helper()

	ctx := context.Background()

	_, err := f.repository.Run(
		ctx,
		"init",
		"--bare",
		"--initial-branch=main",
		"../distribution.git",
	)
	if err != nil {
		f.t.Fatalf("unable to initialize distribution repository: %v", err)
	}

	_, err = f.repository.Run(
		ctx,
		"push",
		"../distribution.git",
		commit+":refs/heads/main",
	)
	if err != nil {
		f.t.Fatalf("unable to populate distribution repository: %v", err)
	}
}

// writeConfiguration creates the package configuration used
// by distribution status integration tests.
func (f *statusFixture) writeConfiguration() {
	f.t.Helper()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(f.t, input)
}
