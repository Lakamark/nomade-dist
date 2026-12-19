package git

import (
	"context"
	"errors"
	"os/exec"
	"testing"
)

func TestRepositoryIsAncestorReturnsTrueForAncestor(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	ancestor, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Second commit")

	descendant, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	result, err := repository.IsAncestor(ctx, ancestor, descendant)
	if err != nil {
		t.Fatalf("unable to determine commit ancestry: %v", err)
	}

	if !result {
		t.Fatal("expected the first commit to be an ancestor of the second")
	}
}

func TestRepositoryIsAncestorReturnsFalseForDescendant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	first, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Second commit")

	second, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	result, err := repository.IsAncestor(ctx, second, first)
	if err != nil {
		t.Fatalf("unexpected ancestry error: %v", err)
	}

	if result {
		t.Fatal("expected the second commit not to be an ancestor of the first")
	}
}

func TestRepositoryIsAncestorReturnsTrueForSameCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	result, err := repository.IsAncestor(ctx, commit, commit)
	if err != nil {
		t.Fatalf("unexpected ancestry error: %v", err)
	}

	if !result {
		t.Fatal("expected a commit to be its own ancestor")
	}
}

func TestRepositoryIsAncestorReturnsFalseForUnrelatedHistories(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial history")

	first, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.Run(ctx, "switch", "--orphan", "independent")
	if err != nil {
		t.Fatalf("unable to create orphan branch: %v", err)
	}

	createTestCommit(t, repository, "Independent history")

	second, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	for _, pair := range [][2]string{
		{first, second},
		{second, first},
	} {
		result, err := repository.IsAncestor(ctx, pair[0], pair[1])
		if err != nil {
			t.Fatalf("unexpected ancestry error: %v", err)
		}

		if result {
			t.Fatal("expected unrelated commits to have no ancestry relationship")
		}
	}
}

func TestRepositoryIsAncestorRejectsUnknownRevision(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		ancestor   string
		descendant string
	}{
		{
			name:       "unknown ancestor",
			ancestor:   "unknown-revision",
			descendant: commit,
		},
		{
			name:       "unknown descendant",
			ancestor:   commit,
			descendant: "unknown-revision",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := repository.IsAncestor(
				ctx,
				tt.ancestor,
				tt.descendant,
			)

			if err == nil {
				t.Fatal("expected a Git error")
			}

			if result {
				t.Fatal("expected a false result")
			}

			var commandError *CommandError
			if !errors.As(err, &commandError) {
				t.Fatalf("expected CommandError, got %T", err)
			}

			var exitError *exec.ExitError
			if !errors.As(err, &exitError) {
				t.Fatalf("expected original Git exit error, got %T", err)
			}

			if exitError.ExitCode() == 1 {
				t.Fatal("unexpected ancestry comparison exit code")
			}
		})
	}
}

func TestRepositoryIsAncestorRejectsEmptyRevisions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	tests := []struct {
		name       string
		ancestor   string
		descendant string
	}{
		{
			name:       "empty ancestor",
			ancestor:   "",
			descendant: "HEAD",
		},
		{
			name:       "empty descendant",
			ancestor:   "HEAD",
			descendant: "",
		},
		{
			name:       "whitespace ancestor",
			ancestor:   " \t ",
			descendant: "HEAD",
		},
		{
			name:       "whitespace descendant",
			ancestor:   "HEAD",
			descendant: " \t ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := repository.IsAncestor(
				ctx,
				tt.ancestor,
				tt.descendant,
			)

			if !errors.Is(err, ErrEmptyRevision) {
				t.Fatalf("expected ErrEmptyRevision, got %v", err)
			}

			if result {
				t.Fatal("expected a false result")
			}
		})
	}
}

func TestRepositoryMergeBaseReturnsCommonAncestor(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Common ancestor")

	ancestor, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Main branch update")

	left, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.Run(ctx, "switch", "-c", "feature", ancestor)
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Feature branch update")

	right, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	base, found, err := repository.MergeBase(ctx, left, right)
	if err != nil {
		t.Fatalf("unexpected merge-base error: %v", err)
	}

	if !found {
		t.Fatal("expected a common ancestor")
	}

	if base != ancestor {
		t.Fatalf("expected %s, got %s", ancestor, base)
	}
}

func TestRepositoryMergeBaseReturnsNotFoundForUnrelatedHistories(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial history")

	left, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.Run(ctx, "switch", "--orphan", "independent")
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Independent history")

	right, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	base, found, err := repository.MergeBase(ctx, left, right)
	if err != nil {
		t.Fatalf("unexpected merge-base error: %v", err)
	}

	if found {
		t.Fatal("expected unrelated histories to have no common ancestor")
	}

	if base != "" {
		t.Errorf("expected empty commit identifier, got %q", base)
	}
}

func TestRepositoryMergeBaseReturnsSameCommitForIdenticalRevisions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	base, found, err := repository.MergeBase(ctx, commit, commit)
	if err != nil {
		t.Fatalf("unexpected merge-base error: %v", err)
	}

	if !found {
		t.Fatal("expected a common ancestor")
	}

	if base != commit {
		t.Errorf("expected %s, got %s", commit, base)
	}
}

func TestRepositoryMergeBaseReturnsAncestorForLinearHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	ancestor, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	createTestCommit(t, repository, "Second commit")
	createTestCommit(t, repository, "Third commit")

	descendant, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		left  string
		right string
	}{
		{
			name:  "ancestor first",
			left:  ancestor,
			right: descendant,
		},
		{
			name:  "descendant first",
			left:  descendant,
			right: ancestor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, found, err := repository.MergeBase(
				ctx,
				tt.left,
				tt.right,
			)
			if err != nil {
				t.Fatalf("unexpected merge-base error: %v", err)
			}

			if !found {
				t.Fatal("expected a common ancestor")
			}

			if base != ancestor {
				t.Errorf("expected %s, got %s", ancestor, base)
			}
		})
	}
}

func TestRepositoryMergeBaseRejectsUnknownRevisions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		left  string
		right string
	}{
		{
			name:  "unknown left revision",
			left:  "unknown-revision",
			right: commit,
		},
		{
			name:  "unknown right revision",
			left:  commit,
			right: "unknown-revision",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, found, err := repository.MergeBase(
				ctx,
				tt.left,
				tt.right,
			)

			if err == nil {
				t.Fatal("expected a Git error")
			}

			if found {
				t.Fatal("expected no common ancestor result")
			}

			if base != "" {
				t.Errorf("expected empty commit, got %q", base)
			}

			var commandError *CommandError
			if !errors.As(err, &commandError) {
				t.Fatalf("expected CommandError, got %T", err)
			}

			var exitError *exec.ExitError
			if !errors.As(err, &exitError) {
				t.Fatalf("expected original Git exit error, got %T", err)
			}

			if exitError.ExitCode() == 1 {
				t.Fatal("unexpected merge-base comparison exit code")
			}
		})
	}
}

func TestRepositoryMergeBaseRejectsEmptyRevisions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	tests := []struct {
		name  string
		left  string
		right string
	}{
		{
			name:  "empty left revision",
			left:  "",
			right: "HEAD",
		},
		{
			name:  "empty right revision",
			left:  "HEAD",
			right: "",
		},
		{
			name:  "whitespace left revision",
			left:  " \t ",
			right: "HEAD",
		},
		{
			name:  "whitespace right revision",
			left:  "HEAD",
			right: " \t ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, found, err := repository.MergeBase(
				ctx,
				tt.left,
				tt.right,
			)

			if !errors.Is(err, ErrEmptyRevision) {
				t.Fatalf("expected ErrEmptyRevision, got %v", err)
			}

			if found {
				t.Fatal("expected no common ancestor result")
			}

			if base != "" {
				t.Errorf("expected empty commit, got %q", base)
			}
		})
	}
}
