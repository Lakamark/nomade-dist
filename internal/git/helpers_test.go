package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// newTestRepository creates an isolated Git repository.
func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	repository := NewRepository(t.TempDir())

	_, err := repository.Run(
		context.Background(),
		"init",
		"--initial-branch=main",
	)
	if err != nil {
		t.Fatalf("unable to initialize repository: %v", err)
	}

	return repository
}

// createTestCommit creates an empty commit with a local test identity.
func createTestCommit(
	t *testing.T,
	repository *Repository,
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

// stageTestFile creates and stages a file in a test repository.
func stageTestFile(
	t *testing.T,
	repository *Repository,
	path string,
	contents string,
) {
	t.Helper()

	filename := filepath.Join(repository.directory, path)

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		t.Fatalf("unable to create test directory: %v", err)
	}

	if err := os.WriteFile(filename, []byte(contents), 0644); err != nil {
		t.Fatalf("unable to write test file: %v", err)
	}

	_, err := repository.Run(context.Background(), "add", "--", path)
	if err != nil {
		t.Fatalf("unable to stage test file: %v", err)
	}
}
