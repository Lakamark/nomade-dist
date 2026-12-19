package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositorySplitSubtreeCachedPopulatesCache(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	extracted, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to extract subtree: %v", err)
	}

	if extracted == "" {
		t.Fatal("expected an extracted commit")
	}

	cached, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to read cache: %v", err)
	}

	if !found {
		t.Fatal("expected cache entry after extraction")
	}

	if cached != extracted {
		t.Errorf("expected cached commit %q, got %q", extracted, cached)
	}
}

func TestRepositorySplitSubtreeCachedReusesExistingExtraction(t *testing.T) {
	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	traceDirectory := t.TempDir()

	coldTrace := filepath.Join(traceDirectory, "cold.log")
	warmTrace := filepath.Join(traceDirectory, "warm.log")

	t.Setenv("GIT_TRACE", filepath.ToSlash(coldTrace))

	first, err := repository.SplitSubtreeCached(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("cold extraction failed: %v", err)
	}

	t.Setenv("GIT_TRACE", filepath.ToSlash(warmTrace))

	second, err := repository.SplitSubtreeCached(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("warm extraction failed: %v", err)
	}

	if first != second {
		t.Fatalf("expected identical commits, got %q and %q", first, second)
	}

	coldOutput, err := os.ReadFile(coldTrace)
	if err != nil {
		t.Fatalf("unable to read cold trace: %v", err)
	}

	warmOutput, err := os.ReadFile(warmTrace)
	if err != nil {
		t.Fatalf("unable to read warm trace: %v", err)
	}

	if !strings.Contains(string(coldOutput), "git-subtree split") {
		t.Fatal("expected cold extraction to execute git subtree split")
	}

	if !strings.Contains(string(warmOutput), "rev-parse") {
		t.Fatal("expected Git commands in warm trace")
	}

	if strings.Contains(string(warmOutput), "git-subtree split") {
		t.Error("expected warm extraction to reuse the cache")
	}
}
