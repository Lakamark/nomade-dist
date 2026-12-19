package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

// newTestRepository creates an isolated Git repository.
func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	repository := NewRepository(t.TempDir())
	testutil.InitRepository(t, repository)

	return repository
}

// createTestCommit creates a commit with a local test identity.
func createTestCommit(
	t *testing.T,
	repository *Repository,
	message string,
) {
	t.Helper()

	testutil.CreateCommit(t, repository, message)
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
