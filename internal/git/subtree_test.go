package git

import (
	"context"
	"errors"
	"testing"
)

func TestRepositorySplitSubtreeReturnsExtractedCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	originalHead, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	expectedTree, err := repository.ResolveSubtree(
		ctx,
		originalHead,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to resolve package subtree: %v", err)
	}

	extractedCommit, err := repository.SplitSubtree(
		ctx,
		originalHead,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to split subtree: %v", err)
	}

	if extractedCommit == "" {
		t.Fatal("expected an extracted commit")
	}

	actualTree, err := repository.ResolveTree(ctx, extractedCommit)
	if err != nil {
		t.Fatalf("unable to resolve extracted tree: %v", err)
	}

	if actualTree != expectedTree {
		t.Errorf("expected tree %q, got %q", expectedTree, actualTree)
	}
}

func TestRepositorySplitSubtreePreservesRepositoryState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	originalHead, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve original HEAD: %v", err)
	}

	originalBranch, err := repository.Run(ctx, "branch", "--show-current")
	if err != nil {
		t.Fatalf("unable to resolve original branch: %v", err)
	}

	originalBranches, err := repository.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/heads/",
	)
	if err != nil {
		t.Fatalf("unable to list original branches: %v", err)
	}

	_, err = repository.SplitSubtree(ctx, originalHead, "packages/core")
	if err != nil {
		t.Fatalf("unable to split subtree: %v", err)
	}

	currentHead, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve current HEAD: %v", err)
	}

	currentBranch, err := repository.Run(ctx, "branch", "--show-current")
	if err != nil {
		t.Fatalf("unable to resolve current branch: %v", err)
	}

	currentBranches, err := repository.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/heads/",
	)
	if err != nil {
		t.Fatalf("unable to list current branches: %v", err)
	}

	if currentHead != originalHead {
		t.Errorf("expected HEAD %q, got %q", originalHead, currentHead)
	}

	if currentBranch != originalBranch {
		t.Errorf("expected branch %q, got %q", originalBranch, currentBranch)
	}

	if currentBranches != originalBranches {
		t.Errorf("expected branches %q, got %q", originalBranches, currentBranches)
	}
}

func TestRepositorySplitSubtreePreservesPackageHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	stageTestFile(t, repository, "README.md", "Monorepo documentation")
	createTestCommit(t, repository, "Add monorepo documentation")

	stageTestFile(t, repository, "packages/core/src/Kernel.php", "<?php")
	createTestCommit(t, repository, "Add Core kernel")

	stageTestFile(t, repository, "docs/architecture.md", "Architecture")
	createTestCommit(t, repository, "Document architecture")

	extractedCommit, err := repository.SplitSubtree(
		ctx,
		"HEAD",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to split subtree: %v", err)
	}

	history, err := repository.Run(
		ctx,
		"log",
		"--reverse",
		"--format=%s",
		extractedCommit,
	)
	if err != nil {
		t.Fatalf("unable to inspect extracted history: %v", err)
	}

	expected := "Add Core package\nAdd Core kernel"

	if history != expected {
		t.Errorf("expected history %q, got %q", expected, history)
	}
}

func TestRepositorySplitSubtreeIsReproducible(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	stageTestFile(t, repository, "packages/core/src/Kernel.php", "<?php")
	createTestCommit(t, repository, "Add Core kernel")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	first, err := repository.SplitSubtree(ctx, commit, "packages/core")
	if err != nil {
		t.Fatalf("first extraction failed: %v", err)
	}

	second, err := repository.SplitSubtree(ctx, commit, "packages/core")
	if err != nil {
		t.Fatalf("second extraction failed: %v", err)
	}

	if first == "" {
		t.Fatal("expected a non-empty extracted commit")
	}

	if first != second {
		t.Errorf("expected identical commits, got %q and %q", first, second)
	}
}

func TestRepositorySplitSubtreeIgnoresUnrelatedChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	first, err := repository.SplitSubtree(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("first extraction failed: %v", err)
	}

	stageTestFile(t, repository, "packages/toolkit/README.md", "Toolkit package")
	createTestCommit(t, repository, "Add Toolkit package")

	stageTestFile(t, repository, "README.md", "Monorepo documentation")
	createTestCommit(t, repository, "Update monorepo documentation")

	second, err := repository.SplitSubtree(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("second extraction failed: %v", err)
	}

	if first == "" {
		t.Fatal("expected a non-empty extracted commit")
	}

	if first != second {
		t.Errorf(
			"expected unrelated changes to preserve extracted commit, got %q and %q",
			first,
			second,
		)
	}
}

func TestRepositorySplitSubtreePreservesUpdateAncestry(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	first, err := repository.SplitSubtree(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("first extraction failed: %v", err)
	}

	stageTestFile(t, repository, "packages/core/src/Kernel.php", "<?php")
	createTestCommit(t, repository, "Add Core kernel")

	second, err := repository.SplitSubtree(ctx, "HEAD", "packages/core")
	if err != nil {
		t.Fatalf("second extraction failed: %v", err)
	}

	if first == second {
		t.Fatal("expected a new extracted commit after a package update")
	}

	_, err = repository.Run(
		ctx,
		"merge-base",
		"--is-ancestor",
		first,
		second,
	)
	if err != nil {
		t.Fatalf("expected previous extraction to be an ancestor: %v", err)
	}
}

func TestRepositorySplitSubtreeRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	tests := []struct {
		name     string
		revision string
		prefix   string
		expected error
	}{
		{
			name:     "empty revision",
			revision: "",
			prefix:   "packages/core",
			expected: ErrEmptyRevision,
		},
		{
			name:     "whitespace revision",
			revision: "   ",
			prefix:   "packages/core",
			expected: ErrEmptyRevision,
		},
		{
			name:     "empty prefix",
			revision: "HEAD",
			prefix:   "",
			expected: ErrEmptyPrefix,
		},
		{
			name:     "whitespace prefix",
			revision: "HEAD",
			prefix:   "   ",
			expected: ErrEmptyPrefix,
		},
		{
			name:     "unknown revision",
			revision: "missing-revision",
			prefix:   "packages/core",
		},
		{
			name:     "missing directory",
			revision: "HEAD",
			prefix:   "packages/missing",
		},
		{
			name:     "file instead of directory",
			revision: "HEAD",
			prefix:   "packages/core/README.md",
		},
		{
			name:     "repository root",
			revision: "HEAD",
			prefix:   ".",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commit, err := repository.SplitSubtree(
				ctx,
				tt.revision,
				tt.prefix,
			)

			if err == nil {
				t.Fatal("expected subtree extraction to fail")
			}

			if commit != "" {
				t.Errorf("expected empty commit, got %q", commit)
			}

			if tt.expected != nil && !errors.Is(err, tt.expected) {
				t.Errorf("expected error %v, got %v", tt.expected, err)
			}
		})
	}
}

func TestRepositorySplitSubtreeRejectsShallowRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	createTestCommit(t, repository, "Add Core package")

	stageTestFile(t, repository, "packages/core/README.md", "Updated Core package")
	createTestCommit(t, repository, "Update Core package")

	destination := t.TempDir()

	_, err := repository.Run(
		ctx,
		"clone",
		"--no-local",
		"--depth=1",
		"--quiet",
		".",
		destination,
	)
	if err != nil {
		t.Fatalf("unable to create shallow clone: %v", err)
	}

	clone := NewRepository(destination)

	shallow, err := clone.IsShallow(ctx)
	if err != nil {
		t.Fatalf("unable to inspect clone: %v", err)
	}

	if !shallow {
		t.Fatal("expected a shallow clone")
	}

	commit, err := clone.SplitSubtree(ctx, "HEAD", "packages/core")

	if !errors.Is(err, ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if commit != "" {
		t.Errorf("expected empty commit, got %q", commit)
	}
}

func TestRepositorySplitSubtreeExtractsHistoricalRevision(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core version 1")
	createTestCommit(t, repository, "Add Core version 1")

	revision, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve historical revision: %v", err)
	}

	stageTestFile(t, repository, "packages/core/README.md", "Core version 2")
	createTestCommit(t, repository, "Update Core to version 2")

	extractedCommit, err := repository.SplitSubtree(
		ctx,
		revision,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to extract historical revision: %v", err)
	}

	contents, err := repository.Run(
		ctx,
		"show",
		extractedCommit+":README.md",
	)
	if err != nil {
		t.Fatalf("unable to read extracted file: %v", err)
	}

	if contents != "Core version 1" {
		t.Errorf("expected historical contents, got %q", contents)
	}
}
