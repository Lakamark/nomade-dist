package git

import (
	"context"
	"errors"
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
