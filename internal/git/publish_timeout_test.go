package git

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestRepositoryPublishPreparedTimesOut verifies that a silent
// remote cannot block publication indefinitely and that an
// uncertain publication preserves the local preparation.
func TestRepositoryPublishPreparedTimesOut(t *testing.T) {
	isolateNetworkTestConfig(t)

	remote, accepted := newSilentRemote(t)

	repository, preparation, target := newPublishTimeoutFixture(
		t,
		remote,
	)

	repository.pushTimeout = time.Second

	before := snapshotReferences(t, repository)

	ctx := context.Background()

	publishCtx, cancel := context.WithTimeout(
		ctx,
		8*time.Second,
	)
	defer cancel()

	err := repository.PublishPrepared(
		publishCtx,
		preparation,
		target,
	)

	assertRemoteConnectionAccepted(t, accepted)

	if err == nil {
		t.Fatal("expected publication to fail")
	}

	if publishCtx.Err() != nil {
		t.Error("push reached the parent deadline")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected push deadline exceeded, got %v", err)
	}

	if !errors.Is(err, ErrPublishUncertain) {
		t.Errorf("expected uncertain publication, got %v", err)
	}

	if errors.Is(err, ErrPublishVerificationFailed) {
		t.Error("unexpected publication verification failure")
	}

	if errors.Is(err, ErrPublishCleanupFailed) {
		t.Error("unexpected publication cleanup failure")
	}

	assertReferencesUnchanged(t, repository, before)
	assertNoTemporaryFetchReferences(t, repository)

	actual, err := repository.PreparedTarget(ctx, preparation)
	if err != nil {
		t.Fatalf("read preserved preparation: %v", err)
	}

	if actual != target {
		t.Fatalf("expected preserved target %q, got %q", target, actual)
	}
}

// TestRepositoryPublishPreparedRespectsParentDeadline verifies
// that an earlier parent deadline interrupts an active push.
func TestRepositoryPublishPreparedRespectsParentDeadline(t *testing.T) {
	isolateNetworkTestConfig(t)

	remote, accepted := newSilentRemote(t)

	repository, preparation, target := newPublishTimeoutFixture(
		t,
		remote,
	)

	repository.pushTimeout = 15 * time.Second

	before := snapshotReferences(t, repository)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	start := time.Now()

	err := repository.PublishPrepared(
		ctx,
		preparation,
		target,
	)

	elapsed := time.Since(start)

	assertRemoteConnectionAccepted(t, accepted)

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("expected parent deadline to expire")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if !errors.Is(err, ErrPublishUncertain) {
		t.Errorf("expected uncertain publication, got %v", err)
	}

	if elapsed >= 10*time.Second {
		t.Fatalf("parent deadline was not respected: %v", elapsed)
	}

	assertReferencesUnchanged(t, repository, before)
	assertNoTemporaryFetchReferences(t, repository)
}

// TestRepositoryPublishPreparedRespectsCancellation verifies
// that cancellation interrupts an active push while preserving
// the preparation and reporting an uncertain publication.
func TestRepositoryPublishPreparedRespectsCancellation(t *testing.T) {
	isolateNetworkTestConfig(t)

	remote, accepted := newSilentRemote(t)

	repository, preparation, target := newPublishTimeoutFixture(
		t,
		remote,
	)

	repository.pushTimeout = 15 * time.Second

	before := snapshotReferences(t, repository)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		8*time.Second,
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

	err := repository.PublishPrepared(
		ctx,
		preparation,
		target,
	)

	cancel()
	<-done

	assertRemoteConnectionAccepted(t, accepted)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		t.Error("cancellation incorrectly reported as a timeout")
	}

	if !errors.Is(err, ErrPublishUncertain) {
		t.Errorf("expected uncertain publication, got %v", err)
	}

	if errors.Is(err, ErrPublishVerificationFailed) {
		t.Error("unexpected publication verification failure")
	}

	if errors.Is(err, ErrPublishCleanupFailed) {
		t.Error("unexpected publication cleanup failure")
	}

	assertReferencesUnchanged(t, repository, before)
	assertNoTemporaryFetchReferences(t, repository)
}

// newPublishTimeoutFixture creates an eligible fast-forward
// publication with an existing local preparation.
func newPublishTimeoutFixture(
	t *testing.T,
	remote string,
) (*Repository, Preparation, string) {
	t.Helper()

	repository := newTestRepository(t)
	ctx := context.Background()

	stageTestFile(t, repository, "logger.txt", "Version 1")
	createTestCommit(t, repository, "Initial version")

	target, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve initial commit: %v", err)
	}

	stageTestFile(t, repository, "logger.txt", "Version 2")
	createTestCommit(t, repository, "Update logger")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve updated commit: %v", err)
	}

	preparation := Preparation{
		Name:   "logger",
		Prefix: "packages/logger",
		Remote: remote,
		Branch: "main",
		Commit: commit,
	}

	_, err = repository.CreatePreparedRef(
		ctx,
		preparation,
		target,
	)
	if err != nil {
		t.Fatalf("create preparation: %v", err)
	}

	return repository, preparation, target
}
