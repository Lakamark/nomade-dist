package distribution_test

import (
	"context"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

// gitFixture manages an isolated Git repository for integration tests.
type gitFixture struct {
	t          testing.TB
	directory  string
	Repository *git.Repository
}

// newGitFixture creates an initialized temporary Git repository.
func newGitFixture(t testing.TB) *gitFixture {
	t.Helper()

	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	return &gitFixture{
		t:          t,
		directory:  directory,
		Repository: repository,
	}
}

// CreateCommit creates a commit using the staged changes.
func (f *gitFixture) CreateCommit(message string) {
	f.t.Helper()

	testutil.CreateCommit(f.t, f.Repository, message)
}

// CreateBranch creates a branch without switching to it.
func (f *gitFixture) CreateBranch(name string) {
	f.t.Helper()

	_, err := f.Repository.Run(
		context.Background(),
		"branch",
		name,
	)
	if err != nil {
		f.t.Fatalf("unable to create branch %q: %v", name, err)
	}
}

// StageFile creates and stages a file in the repository.
func (f *gitFixture) StageFile(path string, contents string) {
	f.t.Helper()

	testutil.StageFile(
		f.t,
		f.Repository,
		f.directory,
		path,
		contents,
	)
}

// CreateAndSwitchBranch creates and switches to a new branch.
func (f *gitFixture) CreateAndSwitchBranch(name string) {
	f.t.Helper()

	_, err := f.Repository.Run(
		context.Background(),
		"switch",
		"-c",
		name,
	)
	if err != nil {
		f.t.Fatalf("unable to create and switch to branch %q: %v", name, err)
	}
}

// SwitchBranch switches to an existing branch.
func (f *gitFixture) SwitchBranch(name string) {
	f.t.Helper()

	_, err := f.Repository.Run(
		context.Background(),
		"switch",
		name,
	)
	if err != nil {
		f.t.Fatalf("unable to switch to branch %q: %v", name, err)
	}
}

// CreateOrphanBranch switches to a new branch with no commit history.
func (f *gitFixture) CreateOrphanBranch(name string) {
	f.t.Helper()

	_, err := f.Repository.Run(
		context.Background(),
		"switch",
		"--orphan",
		name,
	)
	if err != nil {
		f.t.Fatalf("unable to create orphan branch %q: %v", name, err)
	}
}

// Clone creates an isolated clone with the complete repository history.
func (f *gitFixture) Clone() *gitFixture {
	f.t.Helper()

	return f.cloneRepository()
}

// ShallowClone creates an isolated clone with a single commit of history.
func (f *gitFixture) ShallowClone() *gitFixture {
	f.t.Helper()

	return f.cloneRepository("--depth=1")
}

// cloneRepository creates an isolated clone with additional Git options.
func (f *gitFixture) cloneRepository(options ...string) *gitFixture {
	f.t.Helper()

	directory := f.t.TempDir()

	args := []string{"clone", "--no-local"}
	args = append(args, options...)
	args = append(args, ".", directory)

	_, err := f.Repository.Run(context.Background(), args...)
	if err != nil {
		f.t.Fatalf("unable to clone repository: %v", err)
	}

	return &gitFixture{
		t:          f.t,
		directory:  directory,
		Repository: git.NewRepository(directory),
	}
}
