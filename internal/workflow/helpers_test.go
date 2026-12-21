package workflow

import (
	"context"
	"os"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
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

// publicationFixture provides an isolated source repository,
// a local distribution repository and a prepared update.
type publicationFixture struct {
	repository *git.Repository
	builder    *PackageBuilder
	directory  string
	snapshot   git.Preparation
	target     string
}

// newPublicationFixture creates a publication ready for testing.
func newPublicationFixture(t testing.TB) *publicationFixture {
	t.Helper()

	repository, directory := newTestRepository(t)

	fixture := &publicationFixture{
		repository: repository,
		builder:    NewPackageBuilder(repository),
		directory:  directory,
	}

	// Create the original distribution revision.
	fixture.target = fixture.createCommit(t, "Version 1")

	// Initialize the local distribution repository.
	const remote = "./distribution.git"

	fixture.runGit(t, "init", "--bare", "--initial-branch=main", remote)
	fixture.runGit(t, "push", remote, "HEAD:refs/heads/main")

	// Create the package update.
	commit := fixture.createCommit(t, "Version 2")

	fixture.snapshot = git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: remote,
		Branch: "main",
		Commit: commit,
	}

	// Prepare the update.
	_, err := fixture.builder.Prepare(
		context.Background(),
		fixture.snapshot,
		distribution.UpdateAvailable,
		fixture.target,
	)
	if err != nil {
		t.Fatalf("prepare package: %v", err)
	}

	return fixture
}

// runGit executes a Git command in the source repository.
func (f *publicationFixture) runGit(
	t testing.TB,
	args ...string,
) string {
	t.Helper()

	output, err := f.repository.Run(context.Background(), args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}

	return output
}

// createCommit creates and resolves a new source revision.
func (f *publicationFixture) createCommit(
	t testing.TB,
	contents string,
) string {
	t.Helper()

	testutil.StageFile(
		t,
		f.repository,
		f.directory,
		"core.txt",
		contents,
	)

	testutil.CreateCommit(t, f.repository, contents)

	return f.runGit(t, "rev-parse", "HEAD")
}

// remoteHead returns the current distribution revision.
func (f *publicationFixture) remoteHead(t testing.TB) string {
	t.Helper()

	return f.runGit(
		t,
		"--git-dir="+f.snapshot.Remote,
		"rev-parse",
		"refs/heads/main",
	)
}

// preparationRefs returns the remaining preparation references.
func (f *publicationFixture) preparationRefs(t testing.TB) string {
	t.Helper()

	return f.runGit(
		t,
		"for-each-ref",
		"--format=%(refname) %(objectname)",
		"refs/nomadrelay/prepared/"+f.snapshot.Name,
		"refs/nomadrelay/preparation-meta/"+f.snapshot.Name,
	)
}
