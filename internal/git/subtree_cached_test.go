package git

import (
	"context"
	"errors"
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

func TestRepositorySplitSubtreeCachedRejectsMismatchedTree(t *testing.T) {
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

	const prefix = "packages/core"

	// Deliberately cache the monorepo commit instead
	// of the extracted package commit.
	err = repository.writeSubtreeCache(
		ctx,
		revision,
		prefix,
		revision,
	)
	if err != nil {
		t.Fatalf("unable to populate cache: %v", err)
	}

	extracted, err := repository.SplitSubtreeCached(
		ctx,
		revision,
		prefix,
	)

	if !errors.Is(err, ErrSubtreeCacheMismatch) {
		t.Fatalf("expected ErrSubtreeCacheMismatch, got %v", err)
	}

	if extracted != "" {
		t.Errorf("expected no extracted commit, got %q", extracted)
	}

	cached, found, err := repository.readSubtreeCache(
		ctx,
		revision,
		prefix,
	)
	if err != nil {
		t.Fatalf("unable to read cache: %v", err)
	}

	if !found {
		t.Fatal("expected existing cache entry to be preserved")
	}

	if cached != revision {
		t.Errorf("expected unchanged cache entry %q, got %q", revision, cached)
	}
}

func TestRepositorySplitSubtreeCachedTracksHeadChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	const prefix = "packages/core"

	stageTestFile(t, repository, "packages/core/README.md", "Version 1")
	createTestCommit(t, repository, "Add Core package")

	firstRevision, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	first, err := repository.SplitSubtreeCached(ctx, "HEAD", prefix)
	if err != nil {
		t.Fatal(err)
	}

	stageTestFile(t, repository, "packages/core/README.md", "Version 2")
	createTestCommit(t, repository, "Update Core package")

	secondRevision, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	second, err := repository.SplitSubtreeCached(ctx, "HEAD", prefix)
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("expected a new extracted commit after package update")
	}

	for _, entry := range []struct {
		revision string
		expected string
	}{
		{firstRevision, first},
		{secondRevision, second},
	} {
		cached, found, err := repository.readSubtreeCache(
			ctx,
			entry.revision,
			prefix,
		)
		if err != nil {
			t.Fatal(err)
		}

		if !found {
			t.Fatalf("missing cache entry for %s", entry.revision)
		}

		if cached != entry.expected {
			t.Errorf("expected %s, got %s", entry.expected, cached)
		}
	}
}

func TestRepositorySplitSubtreeCachedIsolatesPackages(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "packages/toolkit/README.md", "Toolkit package")

	createTestCommit(t, repository, "Add Core and Toolkit packages")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	core, err := repository.SplitSubtreeCached(
		ctx,
		revision,
		"packages/core",
	)
	if err != nil {
		t.Fatal(err)
	}

	toolkit, err := repository.SplitSubtreeCached(
		ctx,
		revision,
		"packages/toolkit",
	)
	if err != nil {
		t.Fatal(err)
	}

	if core == toolkit {
		t.Fatal("expected distinct extracted commits for different packages")
	}

	for _, entry := range []struct {
		prefix   string
		expected string
	}{
		{"packages/core", core},
		{"packages/toolkit", toolkit},
	} {
		cached, found, err := repository.readSubtreeCache(
			ctx,
			revision,
			entry.prefix,
		)
		if err != nil {
			t.Fatal(err)
		}

		if !found {
			t.Fatalf("missing cache entry for %s", entry.prefix)
		}

		if cached != entry.expected {
			t.Errorf(
				"expected cached commit %s for %s, got %s",
				entry.expected,
				entry.prefix,
				cached,
			)
		}

		if err := repository.validateSubtreeCache(
			ctx,
			revision,
			entry.prefix,
			cached,
		); err != nil {
			t.Fatalf("invalid cache entry for %s: %v", entry.prefix, err)
		}
	}
}

func TestRepositorySplitSubtreeCachedRejectsShallowRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	const prefix = "packages/core"

	stageTestFile(t, repository, "packages/core/README.md", "Version 1")
	createTestCommit(t, repository, "Add Core package")

	stageTestFile(t, repository, "packages/core/README.md", "Version 2")
	createTestCommit(t, repository, "Update Core package")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	extracted, err := repository.SplitSubtree(ctx, revision, prefix)
	if err != nil {
		t.Fatal(err)
	}

	// Make the extracted commit available to the shallow clone.
	_, err = repository.Run(ctx, "branch", "extracted-core", extracted)
	if err != nil {
		t.Fatal(err)
	}

	destination := t.TempDir()

	_, err = repository.Run(
		ctx,
		"clone",
		"--no-local",
		"--depth=1",
		"--no-single-branch",
		"--quiet",
		".",
		destination,
	)
	if err != nil {
		t.Fatal(err)
	}

	clone := NewRepository(destination)

	shallow, err := clone.IsShallow(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !shallow {
		t.Fatal("expected a shallow clone")
	}

	// Populate the cache with a valid extraction.
	err = clone.writeSubtreeCache(ctx, revision, prefix, extracted)
	if err != nil {
		t.Fatal(err)
	}

	err = clone.validateSubtreeCache(ctx, revision, prefix, extracted)
	if err != nil {
		t.Fatalf("expected a valid cached tree: %v", err)
	}

	commit, err := clone.SplitSubtreeCached(ctx, revision, prefix)

	if !errors.Is(err, ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if commit != "" {
		t.Errorf("expected empty commit, got %q", commit)
	}

	cached, found, err := clone.readSubtreeCache(ctx, revision, prefix)
	if err != nil {
		t.Fatal(err)
	}

	if !found || cached != extracted {
		t.Fatal("expected the cache entry to remain unchanged")
	}
}

func TestRepositorySplitSubtreeCachedChecksShallowOnce(t *testing.T) {
	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	traceFile := filepath.Join(t.TempDir(), "cold.json")

	t.Setenv("GIT_TRACE2_EVENT", filepath.ToSlash(traceFile))

	_, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("cold extraction failed: %v", err)
	}

	commands := readGitTraceCommands(t, traceFile)
	count := 0

	for _, args := range commands {
		if len(args) == 3 &&
			args[1] == "rev-parse" &&
			args[2] == "--is-shallow-repository" {
			count++
		}
	}

	if count != 1 {
		t.Fatalf("expected one shallow repository check, got %d", count)
	}
}

func TestRepositorySplitSubtreeCachedResolvesSourceCommitOnce(t *testing.T) {
	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	sourceCommit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve source commit: %v", err)
	}

	traceFile := filepath.Join(t.TempDir(), "cold.json")

	t.Setenv("GIT_TRACE2_EVENT", filepath.ToSlash(traceFile))

	_, err = repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("cold extraction failed: %v", err)
	}

	commands := readGitTraceCommands(t, traceFile)

	headResolutions := 0
	sourceResolutions := 0

	for _, args := range commands {
		if len(args) != 5 ||
			args[1] != "rev-parse" ||
			args[2] != "--verify" ||
			args[3] != "--end-of-options" {
			continue
		}

		switch args[4] {
		case "HEAD^{commit}":
			headResolutions++
		case sourceCommit + "^{commit}":
			sourceResolutions++
		}
	}

	if headResolutions != 1 {
		t.Errorf("expected one HEAD resolution, got %d", headResolutions)
	}

	if sourceResolutions != 0 {
		t.Errorf(
			"expected no redundant source commit resolution, got %d",
			sourceResolutions,
		)
	}
}
