package git

import (
	"context"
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
