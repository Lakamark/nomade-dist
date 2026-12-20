package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rejectFetchReferenceDeletion installs a test hook that rejects
// deletion of temporary fetch references.
func rejectFetchReferenceDeletion(
	t testing.TB,
	repository *Repository,
) {
	t.Helper()

	directory := t.TempDir()
	path := filepath.Join(directory, "reference-transaction")

	hook := `#!/bin/sh
test "$1" = prepared || exit 0

while read -r old new ref; do
    case "$ref" in
        refs/nomadrelay/fetch/*)
            case "$new" in
                *[!0]*) ;;
                *)
                    echo "test: cleanup denied" >&2
                    exit 1
                    ;;
            esac
            ;;
    esac
done

exit 0
`

	err := os.WriteFile(path, []byte(hook), 0755)
	if err != nil {
		t.Fatalf("unable to write reference transaction hook: %v", err)
	}

	_, err = repository.Run(
		context.Background(),
		"config",
		"--local",
		"core.hooksPath",
		filepath.ToSlash(directory),
	)
	if err != nil {
		t.Fatalf("unable to configure test hooks: %v", err)
	}
}

func TestRepositoryFetchBranchReturnsCleanupErrorAfterSuccess(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve remote commit: %v", err)
	}

	local := newTestRepository(t)

	rejectFetchReferenceDeletion(t, local)

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	if err == nil {
		t.Fatal("expected cleanup failure")
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	var cleanupError *CleanupError

	if !errors.As(err, &cleanupError) {
		t.Fatalf("expected *CleanupError, got %T: %v", err, err)
	}

	var commandError *CommandError

	if !errors.As(cleanupError, &commandError) {
		t.Fatalf("expected *CommandError, got %v", cleanupError)
	}

	if commandError.Command != "update-ref" {
		t.Fatalf(
			"expected update-ref command, got %q",
			commandError.Command,
		)
	}

	if !strings.Contains(commandError.Error(), "test: cleanup denied") {
		t.Fatalf("expected cleanup diagnostics, got %v", commandError)
	}

	actual, err := local.Run(
		ctx,
		"for-each-ref",
		"--format=%(objectname)",
		"refs/nomadrelay/fetch/",
	)
	if err != nil {
		t.Fatalf("unable to inspect temporary references: %v", err)
	}

	if actual != expected {
		t.Fatalf(
			"expected fetched commit %q, got %q",
			expected,
			actual,
		)
	}
}

func TestRepositoryFetchBranchPreservesFetchAndCleanupErrors(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	rejectFetchReferenceDeletion(t, local)

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"missing-branch",
	)

	if err == nil {
		t.Fatal("expected fetch and cleanup failures")
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	joined, ok := err.(interface {
		Unwrap() []error
	})
	if !ok {
		t.Fatalf("expected joined errors, got %T: %v", err, err)
	}

	causes := joined.Unwrap()

	if len(causes) != 2 {
		t.Fatalf("expected two errors, got %d", len(causes))
	}

	var fetchError *CommandError

	if !errors.As(causes[0], &fetchError) {
		t.Fatalf("expected fetch command error, got %v", causes[0])
	}

	if fetchError.Command != "fetch" {
		t.Fatalf("expected fetch command, got %q", fetchError.Command)
	}

	var cleanupError *CleanupError

	if errors.As(causes[0], &cleanupError) {
		t.Fatal("unexpected cleanup error in fetch failure")
	}

	if !errors.As(causes[1], &cleanupError) {
		t.Fatalf("expected *CleanupError, got %v", causes[1])
	}

	var cleanupCommandError *CommandError

	if !errors.As(cleanupError, &cleanupCommandError) {
		t.Fatalf("expected cleanup command error, got %v", cleanupError)
	}

	if cleanupCommandError.Command != "update-ref" {
		t.Fatalf(
			"expected update-ref command, got %q",
			cleanupCommandError.Command,
		)
	}

	if !strings.Contains(cleanupCommandError.Error(), "test: cleanup denied") {
		t.Fatalf(
			"expected cleanup diagnostics, got %v",
			cleanupCommandError,
		)
	}
}
