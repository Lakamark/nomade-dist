package git

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSubtreeCacheKeyIsDeterministic(t *testing.T) {
	t.Parallel()

	revision := "23500c85547c82608eb5fc249910dc666f7a168e"
	prefix := "packages/core"

	first := subtreeCacheKey(revision, prefix)
	second := subtreeCacheKey(revision, prefix)

	if first == "" {
		t.Fatal("expected a non-empty cache key")
	}

	if first != second {
		t.Errorf("expected identical cache keys, got %q and %q", first, second)
	}
}

func TestSubtreeCacheKeyDistinguishesPrefixes(t *testing.T) {
	t.Parallel()

	revision := "23500c85547c82608eb5fc249910dc666f7a168e"

	core := subtreeCacheKey(revision, "packages/core")
	toolkit := subtreeCacheKey(revision, "packages/toolkit")

	if core == toolkit {
		t.Fatal("expected different cache keys for different prefixes")
	}
}

func TestSubtreeCacheKeyDistinguishesRevisions(t *testing.T) {
	t.Parallel()

	prefix := "packages/core"

	first := subtreeCacheKey(
		"23500c85547c82608eb5fc249910dc666f7a168e",
		prefix,
	)

	second := subtreeCacheKey(
		"b02cb9d000000000000000000000000000000000",
		prefix,
	)

	if first == second {
		t.Fatal("expected different cache keys for different revisions")
	}
}

func TestSubtreeCacheReferenceUsesVersionedNamespace(t *testing.T) {
	t.Parallel()

	revision := "23500c85547c82608eb5fc249910dc666f7a168e"
	prefix := "packages/core"

	reference := subtreeCacheReference(revision, prefix)
	expected := "refs/nomadrelay/cache/subtree/v1/" + subtreeCacheKey(revision, prefix)

	if reference != expected {
		t.Errorf("expected reference %q, got %q", expected, reference)
	}
}

func TestSubtreeCacheReferenceIsValidGitReference(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	reference := subtreeCacheReference(
		"23500c85547c82608eb5fc249910dc666f7a168e",
		"packages/core",
	)

	if !strings.HasPrefix(reference, "refs/nomadrelay/cache/subtree/v1/") {
		t.Fatalf("unexpected cache reference %q", reference)
	}

	_, err := repository.Run(
		context.Background(),
		"check-ref-format",
		reference,
	)
	if err != nil {
		t.Fatalf("invalid Git cache reference: %v", err)
	}
}

func TestSubtreeCacheReadReturnsMissWhenReferenceIsMissing(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	ctx := context.Background()

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		"packages/core",
	)

	if err != nil {
		t.Fatalf("unexpected cache error: %v", err)
	}

	if found {
		t.Error("expected a cache miss")
	}

	if commit != "" {
		t.Errorf("expected empty commit, got %q", commit)
	}
}

func TestSubtreeCacheReadReturnsCachedCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	reference := subtreeCacheReference(revision, "packages/core")

	_, err = repository.Run(
		ctx,
		"update-ref",
		reference,
		revision,
	)
	if err != nil {
		t.Fatalf("unable to create cache reference: %v", err)
	}

	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		"packages/core",
	)

	if err != nil {
		t.Fatalf("unexpected cache error: %v", err)
	}

	if !found {
		t.Fatal("expected a cache hit")
	}

	if commit != revision {
		t.Errorf("expected commit %q, got %q", revision, commit)
	}
}

func TestSubtreeCacheReadPreservesRepositoryErrors(t *testing.T) {
	t.Parallel()

	repository := NewRepository(t.TempDir())

	commit, found, err := repository.readSubtreeCache(
		context.Background(),
		"23500c85547c82608eb5fc249910dc666f7a168e",
		"packages/core",
	)

	if err == nil {
		t.Fatal("expected a repository error")
	}

	if found {
		t.Error("expected no cache hit")
	}

	if commit != "" {
		t.Errorf("expected empty commit, got %q", commit)
	}
}

func TestSubtreeCacheWriteStoresCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Extracted package")

	extractedCommit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve extracted commit: %v", err)
	}

	createTestCommit(t, repository, "Source revision")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve source revision: %v", err)
	}

	err = repository.writeSubtreeCache(
		ctx,
		revision,
		"packages/core",
		extractedCommit,
	)
	if err != nil {
		t.Fatalf("unable to write cache: %v", err)
	}

	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to read cache: %v", err)
	}

	if !found {
		t.Fatal("expected a cache hit")
	}

	if commit != extractedCommit {
		t.Errorf("expected commit %q, got %q", extractedCommit, commit)
	}
}

func TestSubtreeCacheWriteIsIdempotent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	for i := range 2 {
		err := repository.writeSubtreeCache(
			ctx,
			commit,
			"packages/core",
			commit,
		)

		if err != nil {
			t.Fatalf("cache write %d failed: %v", i+1, err)
		}
	}
}

func TestSubtreeCacheWritePreservesExistingCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Original extraction")

	original, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve original commit: %v", err)
	}

	createTestCommit(t, repository, "Conflicting extraction")

	conflicting, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve conflicting commit: %v", err)
	}

	reference := subtreeCacheReference(original, "packages/core")

	_, err = repository.Run(ctx, "update-ref", reference, original)
	if err != nil {
		t.Fatalf("unable to initialize cache: %v", err)
	}

	err = repository.writeSubtreeCache(
		ctx,
		original,
		"packages/core",
		conflicting,
	)

	if err == nil {
		t.Fatal("expected conflicting cache write to fail")
	}

	actual, found, err := repository.readSubtreeCache(
		ctx,
		original,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to inspect cache: %v", err)
	}

	if !found || actual != original {
		t.Fatal("expected original cache entry to be preserved")
	}
}

func TestSubtreeCacheConcurrentWritesPreserveSingleWinner(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository := newTestRepository(t)

	createTestCommit(t, repository, "First extraction")

	first, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve first commit: %v", err)
	}

	createTestCommit(t, repository, "Second extraction")

	second, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve second commit: %v", err)
	}

	type result struct {
		commit string
		err    error
	}

	start := make(chan struct{})
	results := make(chan result, 2)

	for _, commit := range []string{first, second} {
		go func() {
			<-start

			err := repository.writeSubtreeCache(
				ctx,
				first,
				"packages/core",
				commit,
			)

			results <- result{
				commit: commit,
				err:    err,
			}
		}()
	}

	close(start)

	successes := 0
	failures := 0
	winner := ""

	for range 2 {
		result := <-results

		if result.err != nil {
			failures++
			continue
		}

		successes++
		winner = result.commit
	}

	if successes != 1 || failures != 1 {
		t.Fatalf(
			"expected one success and one failure, got %d successes and %d failures",
			successes,
			failures,
		)
	}

	cached, found, err := repository.readSubtreeCache(
		ctx,
		first,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to read cache: %v", err)
	}

	if !found {
		t.Fatal("expected a cache entry")
	}

	if cached != winner {
		t.Errorf("expected cached commit %q, got %q", winner, cached)
	}
}

func TestSubtreeCacheConcurrentIdenticalWritesSucceed(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial extraction")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve commit: %v", err)
	}

	const workers = 4

	start := make(chan struct{})
	results := make(chan error, workers)

	for range workers {
		go func() {
			<-start

			results <- repository.writeSubtreeCache(
				ctx,
				commit,
				"packages/core",
				commit,
			)
		}()
	}

	close(start)

	for range workers {
		if err := <-results; err != nil {
			t.Errorf("unexpected concurrent cache write error: %v", err)
		}
	}

	cached, found, err := repository.readSubtreeCache(
		ctx,
		commit,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to read cache: %v", err)
	}

	if !found {
		t.Fatal("expected a cache entry")
	}

	if cached != commit {
		t.Errorf("expected cached commit %q, got %q", commit, cached)
	}
}

func TestSubtreeCacheRejectsMismatchedTree(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve source revision: %v", err)
	}

	stageTestFile(t, repository, "README.md", "Incorrect distribution")
	createTestCommit(t, repository, "Create incorrect distribution")

	incorrect, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve incorrect commit: %v", err)
	}

	err = repository.validateSubtreeCache(
		ctx,
		revision,
		"packages/core",
		incorrect,
	)

	if !errors.Is(err, ErrSubtreeCacheMismatch) {
		t.Fatalf("expected ErrSubtreeCacheMismatch, got %v", err)
	}
}

func TestSubtreeCacheAcceptsMatchingTree(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve source revision: %v", err)
	}

	extractedCommit, err := repository.SplitSubtree(
		ctx,
		revision,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to extract subtree: %v", err)
	}

	err = repository.validateSubtreeCache(
		ctx,
		revision,
		"packages/core",
		extractedCommit,
	)
	if err != nil {
		t.Fatalf("expected matching subtree, got %v", err)
	}
}

// TestSubtreeCacheReadRejectsNonCommitReference verifies that
// an existing cache reference pointing to a tree object cannot
// be treated as a valid cached commit or a cache miss.
func TestSubtreeCacheReadRejectsNonCommitReference(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD: %v", err)
	}

	// Resolve a tree object instead of a commit.
	tree, err := repository.Run(
		ctx,
		"rev-parse",
		"HEAD^{tree}",
	)
	if err != nil {
		t.Fatalf("resolve tree: %v", err)
	}

	const prefix = "packages/core"

	reference := subtreeCacheReference(revision, prefix)

	// Simulate an invalid cache entry.
	_, err = repository.Run(
		ctx,
		"update-ref",
		"--no-deref",
		reference,
		tree,
	)
	if err != nil {
		t.Fatalf("create invalid cache reference: %v", err)
	}

	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		prefix,
	)

	if err == nil {
		t.Fatal("expected invalid cache reference error")
	}

	if found {
		t.Error("invalid cache entry reported as a cache hit")
	}

	if commit != "" {
		t.Errorf("unexpected cached commit: %q", commit)
	}

	// Reading an invalid entry must not modify the reference.
	actual, err := repository.Run(
		ctx,
		"rev-parse",
		"--verify",
		reference,
	)
	if err != nil {
		t.Fatalf("read original cache reference: %v", err)
	}

	if actual != tree {
		t.Fatal("cache lookup modified the invalid reference")
	}
}

// TestSubtreeCacheWriteRejectsMissingCommit verifies that
// a nonexistent commit cannot create a subtree cache entry.
func TestSubtreeCacheWriteRejectsMissingCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD: %v", err)
	}

	const prefix = "packages/core"

	// Match the repository object format without assuming SHA-1.
	missingCommit := strings.Repeat("f", len(revision))

	err = repository.writeSubtreeCache(
		ctx,
		revision,
		prefix,
		missingCommit,
	)

	if err == nil {
		t.Fatal("expected missing commit rejection")
	}

	// A rejected write must leave the cache empty.
	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		prefix,
	)
	if err != nil {
		t.Fatalf("read cache after rejected write: %v", err)
	}

	if found {
		t.Error("rejected write created a cache entry")
	}

	if commit != "" {
		t.Errorf("unexpected cached commit: %q", commit)
	}

	// The source revision must remain unchanged.
	head, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD after rejected write: %v", err)
	}

	if head != revision {
		t.Fatal("rejected cache write modified HEAD")
	}
}

// TestSubtreeCacheValidationPreservesResolutionErrors verifies
// that invalid source paths and missing cached commits return
// resolution errors instead of tree mismatch errors.
func TestSubtreeCacheValidationPreservesResolutionErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(
		t,
		repository,
		"packages/core/README.md",
		"Core package",
	)

	createTestCommit(t, repository, "Add core package")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve source revision: %v", err)
	}

	missingCommit := strings.Repeat("f", len(revision))

	tests := []struct {
		name   string
		prefix string
		commit string
	}{
		{
			name:   "missing source directory",
			prefix: "packages/missing",
			commit: revision,
		},
		{
			name:   "missing cached commit",
			prefix: "packages/core",
			commit: missingCommit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repository.validateSubtreeCache(
				ctx,
				revision,
				tt.prefix,
				tt.commit,
			)

			if err == nil {
				t.Fatal("expected a resolution error")
			}

			if errors.Is(err, ErrSubtreeCacheMismatch) {
				t.Fatal("resolution error reported as tree mismatch")
			}

			var commandErr *CommandError

			if !errors.As(err, &commandErr) {
				t.Fatalf("expected Git command error, got %v", err)
			}

			// Validation must preserve the source revision.
			head, err := repository.Head(ctx)
			if err != nil {
				t.Fatalf("resolve HEAD after validation: %v", err)
			}

			if head != revision {
				t.Fatal("cache validation modified HEAD")
			}
		})
	}
}

// TestSubtreeCacheWritePreservesInvalidExistingReference verifies
// that a conflicting invalid cache entry is never overwritten.
//
// Both the original write failure and the subsequent read failure
// must remain available to the caller.
func TestSubtreeCacheWritePreservesInvalidExistingReference(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD: %v", err)
	}

	tree, err := repository.Run(
		ctx,
		"rev-parse",
		"HEAD^{tree}",
	)
	if err != nil {
		t.Fatalf("resolve tree: %v", err)
	}

	const prefix = "packages/core"

	reference := subtreeCacheReference(revision, prefix)

	// Install an existing cache entry pointing to a tree.
	_, err = repository.Run(
		ctx,
		"update-ref",
		"--no-deref",
		reference,
		tree,
	)
	if err != nil {
		t.Fatalf("create invalid cache entry: %v", err)
	}

	// Attempt to replace the existing entry with a valid commit.
	err = repository.writeSubtreeCache(
		ctx,
		revision,
		prefix,
		revision,
	)

	if err == nil {
		t.Fatal("expected conflicting cache write failure")
	}

	// Verify that both Git failures remain accessible.
	var joined interface {
		Unwrap() []error
	}

	if !errors.As(err, &joined) {
		t.Fatalf("expected joined errors, got %v", err)
	}

	failures := joined.Unwrap()

	if len(failures) != 2 {
		t.Fatalf(
			"expected two errors, got %d",
			len(failures),
		)
	}

	expectedCommands := []string{
		"update-ref",
		"rev-parse",
	}

	for i, failure := range failures {
		var commandErr *CommandError

		if !errors.As(failure, &commandErr) {
			t.Fatalf("expected Git command error, got %v", failure)
		}

		if commandErr.Command != expectedCommands[i] {
			t.Errorf(
				"expected command %q, got %q",
				expectedCommands[i],
				commandErr.Command,
			)
		}
	}

	// The conflicting entry must remain untouched.
	actual, err := repository.Run(
		ctx,
		"rev-parse",
		"--verify",
		reference,
	)
	if err != nil {
		t.Fatalf("read existing cache reference: %v", err)
	}

	if actual != tree {
		t.Fatal("conflicting cache entry was overwritten")
	}
}

// TestSubtreeCacheWritePreservesCancellation verifies that
// cancellation during an active Git reference update preserves
// the context error and leaves the cache unchanged.
func TestSubtreeCacheWritePreservesCancellation(t *testing.T) {
	isolateGitConfig(t)

	// Use file-backed references for deterministic lock contention.
	t.Setenv("GIT_DEFAULT_REF_FORMAT", "files")

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD: %v", err)
	}

	const prefix = "packages/core"

	reference := subtreeCacheReference(revision, prefix)

	// Keep Git waiting for the reference lock long enough
	// to observe and cancel the update operation.
	_, err = repository.Run(
		ctx,
		"config",
		"core.filesRefLockTimeout",
		"30000",
	)
	if err != nil {
		t.Fatalf("configure reference lock timeout: %v", err)
	}

	lockPath := filepath.Join(
		repository.directory,
		".git",
		filepath.FromSlash(reference)+".lock",
	)

	if err := os.MkdirAll(filepath.Dir(lockPath), 0700); err != nil {
		t.Fatalf("create lock directory: %v", err)
	}

	if err := os.WriteFile(lockPath, nil, 0600); err != nil {
		t.Fatalf("create reference lock: %v", err)
	}

	traceFile := filepath.Join(t.TempDir(), "cache-write.json")

	t.Setenv("GIT_TRACE2_EVENT", filepath.ToSlash(traceFile))

	writeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	result := make(chan error, 1)

	go func() {
		result <- repository.writeSubtreeCache(
			writeCtx,
			revision,
			prefix,
			revision,
		)
	}()

	// Wait until Git starts update-ref before canceling.
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	var inspectProcess func()

waitForUpdate:
	for {
		select {
		case err := <-result:
			t.Fatalf("cache write completed before cancellation: %v", err)

		case <-timeout.C:
			cancel()
			<-result
			t.Fatal("timed out waiting for git update-ref")

		case <-ticker.C:
			data, err := os.ReadFile(traceFile)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}

				cancel()
				<-result
				t.Fatalf("read Git trace: %v", err)
			}

			for _, line := range strings.Split(string(data), "\n") {
				var event gitTraceEvent

				// Trace events may still be in the process of being written.
				if json.Unmarshal([]byte(line), &event) != nil {
					continue
				}

				if event.Event == "start" &&
					len(event.Argv) >= 4 &&
					event.Argv[1] == "update-ref" &&
					event.Argv[3] == reference {

					inspectProcess = observeGitProcess(t, event.SID)

					break waitForUpdate
				}
			}
		}
	}

	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}

		var commandErr *CommandError

		if !errors.As(err, &commandErr) {
			t.Fatalf("expected Git command error, got %v", err)
		}

		if commandErr.Command != "update-ref" {
			t.Fatalf(
				"expected update-ref cancellation, got %q",
				commandErr.Command,
			)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("cache write did not respond to cancellation")
	}

	// Verify whether the actual Git process survived cancellation.
	inspectProcess()

	// Release the artificial lock before verifying repository state.
	if err := os.Remove(lockPath); err != nil {
		t.Fatalf("remove reference lock: %v", err)
	}

	commit, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		prefix,
	)
	if err != nil {
		t.Fatalf("read cache after cancellation: %v", err)
	}

	if found || commit != "" {
		t.Fatal("canceled write created a cache entry")
	}

	head, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD after cancellation: %v", err)
	}

	if head != revision {
		t.Fatal("canceled cache write modified HEAD")
	}
}
