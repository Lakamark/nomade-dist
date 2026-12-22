package git

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPublishPreparedPreservesPreparationAfterVerificationTimeout
// verifies that a successful push followed by a fetch timeout
// preserves the local preparation for manual recovery.
func TestPublishPreparedPreservesPreparationAfterVerificationTimeout(
	t *testing.T,
) {
	isolateNetworkTestConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "file")

	ctx := context.Background()

	remote := NewRepository(t.TempDir())

	_, err := remote.Run(
		ctx,
		"init",
		"--bare",
		"--initial-branch=main",
	)
	if err != nil {
		t.Fatalf("initialize bare distribution: %v", err)
	}

	repository, preparation, target := newPublishTimeoutFixture(
		t,
		remote.directory,
	)

	// Initialize the distribution with the original target.
	_, err = repository.Run(
		ctx,
		"push",
		"--",
		remote.directory,
		target+":refs/heads/main",
	)
	if err != nil {
		t.Fatalf("initialize distribution branch: %v", err)
	}

	original, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("resolve initial distribution HEAD: %v", err)
	}

	if original != target {
		t.Fatalf("expected initial target %q, got %q", target, original)
	}

	before := snapshotReferences(t, repository)

	// Trace only operations performed after distribution setup.
	tracePath := filepath.Join(t.TempDir(), "git-trace.json")

	t.Setenv("GIT_TRACE2_EVENT", filepath.ToSlash(tracePath))

	// Allow the push to complete normally, but force the
	// subsequent verification fetch to expire immediately.
	repository.fetchTimeout = time.Nanosecond

	publishCtx, cancel := context.WithTimeout(
		ctx,
		15*time.Second,
	)
	defer cancel()

	err = repository.PublishPrepared(
		publishCtx,
		preparation,
		target,
	)

	if err == nil {
		t.Fatal("expected publication verification to fail")
	}

	if publishCtx.Err() != nil {
		t.Error("publication reached the parent deadline")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected verification timeout, got %v", err)
	}

	if !errors.Is(err, ErrPublishVerificationFailed) {
		t.Errorf("expected verification failure, got %v", err)
	}

	if errors.Is(err, ErrPublishUncertain) {
		t.Error("successful push incorrectly classified as uncertain")
	}

	if errors.Is(err, ErrPublishCleanupFailed) {
		t.Error("unexpected publication cleanup failure")
	}

	// Inspect the destination independently of FetchBranch.
	published, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("resolve published distribution HEAD: %v", err)
	}

	if published != preparation.Commit {
		t.Fatalf(
			"expected published commit %q, got %q",
			preparation.Commit,
			published,
		)
	}

	// The failed verification must preserve the preparation.
	assertReferencesUnchanged(t, repository, before)
	assertNoTemporaryFetchReferences(t, repository)

	preservedTarget, err := repository.PreparedTarget(
		ctx,
		preparation,
	)
	if err != nil {
		t.Fatalf("read preserved preparation: %v", err)
	}

	if preservedTarget != target {
		t.Fatalf(
			"expected original preparation target %q, got %q",
			target,
			preservedTarget,
		)
	}

	pushCount := countGitTraceCommands(t, tracePath, "push")

	if pushCount != 1 {
		t.Fatalf("expected exactly one push, got %d", pushCount)
	}
}

// countGitTraceCommands counts Git command events without
// inspecting or exposing command-line arguments.
func countGitTraceCommands(
	t *testing.T,
	path string,
	command string,
) int {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open Git trace: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	count := 0

	for {
		var event struct {
			Event string `json:"event"`
			Name  string `json:"name"`
		}

		err := decoder.Decode(&event)

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatalf("decode Git trace: %v", err)
		}

		if event.Event == "cmd_name" && event.Name == command {
			count++
		}
	}

	return count
}
