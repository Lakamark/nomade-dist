package git

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRepositoryFetchBranchReturnsRemoteCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	_, err := remote.Run(ctx, "switch", "-c", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	stageTestFile(t, remote, "README.md", "NomadRelay Core\n")
	createTestCommit(t, remote, "Distribution commit")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve remote commit: %v", err)
	}

	_, err = remote.Run(ctx, "switch", "main")
	if err != nil {
		t.Fatalf("unable to switch to main branch: %v", err)
	}

	local := newTestRepository(t)

	actual, err := local.FetchBranch(
		ctx,
		remote.directory,
		"distribution",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchSupportsNestedBranchNames(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	branch := "feature/distribution/core"

	_, err := remote.Run(ctx, "switch", "-c", branch)
	if err != nil {
		t.Fatalf("unable to create nested branch: %v", err)
	}

	stageTestFile(t, remote, "README.md", "Nested branch content\n")
	createTestCommit(t, remote, "Update nested branch")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve nested branch: %v", err)
	}

	_, err = remote.Run(ctx, "switch", "main")
	if err != nil {
		t.Fatalf("unable to switch to main branch: %v", err)
	}

	local := newTestRepository(t)

	actual, err := local.FetchBranch(
		ctx,
		remote.directory,
		branch,
	)
	if err != nil {
		t.Fatalf("unable to fetch nested branch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchSupportsSuccessiveUpdates(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial remote commit")

	local := newTestRepository(t)

	firstExpected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve initial remote commit: %v", err)
	}

	first, err := local.FetchBranch(ctx, remote.directory, "main")
	if err != nil {
		t.Fatalf("unable to fetch initial remote commit: %v", err)
	}

	if first != firstExpected {
		t.Fatalf("expected commit %q, got %q", firstExpected, first)
	}

	stageTestFile(t, remote, "README.md", "Updated content\n")
	createTestCommit(t, remote, "Update remote repository")

	secondExpected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve updated remote commit: %v", err)
	}

	second, err := local.FetchBranch(ctx, remote.directory, "main")
	if err != nil {
		t.Fatalf("unable to fetch updated remote commit: %v", err)
	}

	if second != secondExpected {
		t.Fatalf("expected commit %q, got %q", secondExpected, second)
	}

	if first == second {
		t.Fatal("expected distinct commits after remote update")
	}
}

func TestRepositoryFetchBranchDoesNotReturnStaleCommitAfterFailure(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial remote commit")

	_, err := remote.Run(ctx, "branch", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	local := newTestRepository(t)

	first, err := local.FetchBranch(
		ctx,
		remote.directory,
		"distribution",
	)
	if err != nil {
		t.Fatalf("unable to fetch distribution branch: %v", err)
	}

	if first == "" {
		t.Fatal("expected a commit from the first fetch")
	}

	_, err = remote.Run(ctx, "branch", "-d", "distribution")
	if err != nil {
		t.Fatalf("unable to delete distribution branch: %v", err)
	}

	second, err := local.FetchBranch(
		ctx,
		remote.directory,
		"distribution",
	)

	if err == nil {
		t.Fatal("expected fetch to fail for deleted branch")
	}

	if second != "" {
		t.Fatalf(
			"expected an empty commit after failed fetch, got %q",
			second,
		)
	}
}

func TestRepositoryFetchBranchRejectsMissingRemoteRepository(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()
	local := newTestRepository(t)

	remote := filepath.Join(t.TempDir(), "missing-repository")

	commit, err := local.FetchBranch(ctx, remote, "main")

	if err == nil {
		t.Fatal("expected fetch to fail for missing repository")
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

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected *exec.ExitError, got %v", err)
	}

	if len(exitError.Stderr) == 0 {
		t.Fatal("expected Git error diagnostics")
	}
}
