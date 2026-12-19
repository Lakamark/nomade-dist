package testutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// GitRunner executes Git commands for test fixtures.
type GitRunner interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// InitRepository initializes a Git repository with a main branch.
func InitRepository(t testing.TB, repository GitRunner) {
	t.Helper()

	_, err := repository.Run(
		context.Background(),
		"init",
		"--initial-branch=main",
	)
	if err != nil {
		t.Fatalf("unable to initialize repository: %v", err)
	}
}

// CreateCommit creates a Git commit, allowing an empty tree.
func CreateCommit(
	t testing.TB,
	repository GitRunner,
	message string,
) {
	t.Helper()

	_, err := repository.Run(
		context.Background(),
		"-c", "user.name=NomadRelay Tests",
		"-c", "user.email=tests@example.com",
		"-c", "commit.gpgSign=false",
		"commit",
		"--allow-empty",
		"-m", message,
	)
	if err != nil {
		t.Fatalf("unable to create commit: %v", err)
	}
}

// StageFile creates and stages a file in a test repository.
func StageFile(
	t testing.TB,
	repository GitRunner,
	directory string,
	path string,
	contents string,
) {
	t.Helper()

	filename := filepath.Join(directory, path)

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		t.Fatalf("unable to create test directory: %v", err)
	}

	if err := os.WriteFile(filename, []byte(contents), 0644); err != nil {
		t.Fatalf("unable to write test file: %v", err)
	}

	_, err := repository.Run(
		context.Background(),
		"add", "--", path,
	)
	if err != nil {
		t.Fatalf("unable to stage test file: %v", err)
	}
}
