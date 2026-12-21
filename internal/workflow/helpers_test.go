package workflow

import (
	"os"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/testutil"
)

// isolateGitConfig prevents tests from inheriting external
// Git configuration.
//
// Tests using this helper must not run in parallel.
func isolateGitConfig(t testing.TB) {
	t.Helper()

	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")
}

// newTestRepository creates an isolated Git repository.
func newTestRepository(t testing.TB) (*git.Repository, string) {
	t.Helper()

	isolateGitConfig(t)

	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	return repository, directory
}
