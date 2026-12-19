package git

import (
	"os"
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

// isolateGitConfig prevents tests from inheriting system,
// global and command-level Git configuration.
//
// Tests using this helper must not run in parallel.
func isolateGitConfig(t testing.TB) {
	t.Helper()

	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")
}
