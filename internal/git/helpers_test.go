package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

// corruptGitConfig replaces the test repository configuration
// with invalid Git configuration syntax.
func corruptGitConfig(t testing.TB, repository *Repository) {
	t.Helper()

	path := filepath.Join(repository.directory, ".git", "config")

	err := os.WriteFile(
		path,
		[]byte("[invalid configuration\n"),
		0644,
	)
	if err != nil {
		t.Fatalf("unable to write invalid Git configuration: %v", err)
	}
}

// assertTransportDenied verifies that Git rejected the requested
// transport without returning a commit identifier.
func assertTransportDenied(
	t testing.TB,
	commit string,
	err error,
	protocol string,
) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected %q transport to be denied", protocol)
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	var commandError *CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *CommandError, got %T: %v", err, err)
	}

	if commandError.Command != "fetch" {
		t.Fatalf("expected fetch command, got %q", commandError.Command)
	}

	expected := "transport '" + protocol + "' not allowed"

	if !strings.Contains(commandError.Error(), expected) {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

// assertNoTemporaryFetchReferences verifies that no temporary
// fetch references remain in the repository.
func assertNoTemporaryFetchReferences(
	t testing.TB,
	repository *Repository,
) {
	t.Helper()

	references, err := repository.Run(
		context.Background(),
		"for-each-ref",
		"--format=%(refname)",
		"refs/nomadrelay/fetch/",
	)
	if err != nil {
		t.Fatalf("unable to list temporary references: %v", err)
	}

	if references != "" {
		t.Fatalf("expected no temporary references, got %q", references)
	}
}
