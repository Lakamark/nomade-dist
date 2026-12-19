package git

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRepositoryFetchBranchRejectsCanceledContext(t *testing.T) {
	t.Parallel()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	assertNoTemporaryFetchReferences(t, local)
}

func TestRepositoryFetchBranchPreservesCancellationDuringFetch(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https")
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")

	local := newTestRepository(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	remote, connected := newBlockingGitServer(t, cancel)

	commit, err := local.FetchBranch(ctx, remote, "main")

	select {
	case <-connected:
	default:
		t.Fatalf("Git did not reach the test server: %v", err)
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	assertNoTemporaryFetchReferences(t, local)
}

func TestRepositoryFetchBranchPreservesDeadlineExceededDuringFetch(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https")
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")

	local := newTestRepository(t)

	remote, connected := newBlockingGitServer(t, nil)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	commit, err := local.FetchBranch(ctx, remote, "main")

	select {
	case <-connected:
	default:
		t.Fatalf("Git did not reach the test server: %v", err)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	assertNoTemporaryFetchReferences(t, local)
}
