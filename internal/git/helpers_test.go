package git

import (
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

	testutil.StageFile(
		t,
		repository,
		repository.directory,
		path,
		contents,
	)
}
