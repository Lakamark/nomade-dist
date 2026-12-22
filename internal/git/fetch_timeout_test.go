package git

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestRepositoryFetchBranchTimesOut verifies that a silent
// remote cannot block a fetch indefinitely.
func TestRepositoryFetchBranchTimesOut(t *testing.T) {
	isolateNetworkTestConfig(t)

	repository := newTestRepository(t)
	repository.fetchTimeout = time.Second

	remote, accepted := newSilentRemote(t)

	// Independent safety limit for the test itself.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		6*time.Second,
	)
	defer cancel()

	commit, err := repository.FetchBranch(
		ctx,
		remote,
		"main",
	)

	assertRemoteConnectionAccepted(t, accepted)

	if commit != "" {
		t.Error("unexpected commit returned after timeout")
	}

	if ctx.Err() != nil {
		t.Fatal("fetch exceeded its own timeout and reached the parent deadline")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected fetch deadline exceeded, got %v", err)
	}

	assertNoTemporaryFetchReferences(t, repository)
}

// TestRepositoryFetchBranchRespectsParentDeadline verifies that
// a shorter parent deadline takes precedence over the fetch timeout.
func TestRepositoryFetchBranchRespectsParentDeadline(t *testing.T) {
	isolateNetworkTestConfig(t)

	repository := newTestRepository(t)
	repository.fetchTimeout = 10 * time.Second

	remote, accepted := newSilentRemote(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)
	defer cancel()

	start := time.Now()

	commit, err := repository.FetchBranch(
		ctx,
		remote,
		"main",
	)

	elapsed := time.Since(start)

	assertRemoteConnectionAccepted(t, accepted)

	if commit != "" {
		t.Error("unexpected commit returned after parent deadline")
	}

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("expected parent deadline to expire")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if elapsed >= 6*time.Second {
		t.Fatalf("parent deadline was not respected: %v", elapsed)
	}

	assertNoTemporaryFetchReferences(t, repository)
}

// TestRepositoryFetchBranchRespectsCancellation verifies that
// cancellation interrupts an active fetch before its own timeout.
func TestRepositoryFetchBranchRespectsCancellation(t *testing.T) {
	isolateNetworkTestConfig(t)

	repository := newTestRepository(t)
	repository.fetchTimeout = 10 * time.Second

	remote, accepted := newSilentRemote(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		6*time.Second,
	)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		select {
		case <-accepted:
			cancel()
		case <-ctx.Done():
		}
	}()

	commit, err := repository.FetchBranch(
		ctx,
		remote,
		"main",
	)

	cancel()
	<-done

	assertRemoteConnectionAccepted(t, accepted)

	if commit != "" {
		t.Error("unexpected commit returned after cancellation")
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		t.Error("cancellation incorrectly reported as a timeout")
	}

	assertNoTemporaryFetchReferences(t, repository)
}

// TestRepositoryFetchBranchRecoversAfterTimeout verifies that
// a timed-out fetch does not prevent subsequent operations.
func TestRepositoryFetchBranchRecoversAfterTimeout(t *testing.T) {
	isolateNetworkTestConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:file")

	repository := newTestRepository(t)
	repository.fetchTimeout = time.Second

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial distribution commit")

	expected, err := remote.Head(context.Background())
	if err != nil {
		t.Fatalf("resolve remote HEAD: %v", err)
	}

	silentRemote, accepted := newSilentRemote(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	// The first fetch must expire.
	commit, err := repository.FetchBranch(
		ctx,
		silentRemote,
		"main",
	)

	assertRemoteConnectionAccepted(t, accepted)

	if commit != "" {
		t.Error("unexpected commit returned after timeout")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected fetch timeout, got %v", err)
	}

	if ctx.Err() != nil {
		t.Fatal("fetch timeout affected the parent context")
	}

	assertNoTemporaryFetchReferences(t, repository)

	// Reuse the same repository and parent context.
	actual, err := repository.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("fetch after timeout failed: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}

	if ctx.Err() != nil {
		t.Fatal("parent context unexpectedly expired")
	}

	assertNoTemporaryFetchReferences(t, repository)
}
