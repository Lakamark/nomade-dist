package git

import (
	"context"
	"errors"
	"os/exec"
	"testing"
)

func TestRepositoryResolveTreeReturnsCommitTree(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	expected, err := repository.Run(ctx, "log", "-1", "--format=%T")
	if err != nil {
		t.Fatalf("unable to resolve expected tree: %v", err)
	}

	actual, err := repository.ResolveTree(ctx, commit)
	if err != nil {
		t.Fatalf("unable to resolve commit tree: %v", err)
	}

	if actual != expected {
		t.Errorf("expected tree %q, got %q", expected, actual)
	}

	if actual == commit {
		t.Error("expected tree and commit identifiers to differ")
	}
}

func TestRepositoryResolveTreeRejectsUnknownRevision(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	tree, err := repository.ResolveTree(
		context.Background(),
		"missing-revision",
	)

	if err == nil {
		t.Fatal("expected unknown revision to fail")
	}

	if tree != "" {
		t.Errorf("expected empty tree, got %q", tree)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected an exec.ExitError, got %T", err)
	}
}

func TestRepositoryResolveSubtreeReturnsPackageTree(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	expected, err := repository.Run(
		ctx,
		"ls-tree",
		"--format=%(objectname)",
		commit,
		"--",
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to resolve expected subtree: %v", err)
	}

	if expected == "" {
		t.Fatal("expected package subtree to exist")
	}

	actual, err := repository.ResolveSubtree(
		ctx,
		commit,
		"packages/core",
	)
	if err != nil {
		t.Fatalf("unable to resolve subtree: %v", err)
	}

	if actual != expected {
		t.Errorf("expected subtree %q, got %q", expected, actual)
	}
}

func TestRepositoryResolveSubtreeRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	stageTestFile(t, repository, "packages/core/README.md", "Core package")
	stageTestFile(t, repository, "README.md", "Monorepo documentation")

	createTestCommit(t, repository, "Add Core package")

	tests := []struct {
		name     string
		revision string
		prefix   string
	}{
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
			name:     "unknown revision",
			revision: "missing-revision",
			prefix:   "packages/core",
		},
		{
			name:     "empty prefix",
			revision: "HEAD",
			prefix:   "",
		},
		{
			name:     "empty revision",
			revision: "",
			prefix:   "packages/core",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := repository.ResolveSubtree(
				context.Background(),
				tt.revision,
				tt.prefix,
			)

			if err == nil {
				t.Fatal("expected subtree resolution to fail")
			}

			if tree != "" {
				t.Errorf("expected empty tree, got %q", tree)
			}
		})
	}
}
