package git

import (
	"context"
	"errors"
	"os/exec"
	"testing"
)

func TestRepositoryHeadReturnsCurrentCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	expected, err := repository.Run(ctx, "log", "-1", "--format=%H")
	if err != nil {
		t.Fatalf("unable to resolve expected commit: %v", err)
	}

	actual, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD: %v", err)
	}

	if actual != expected {
		t.Errorf("expected HEAD %q, got %q", expected, actual)
	}
}

func TestRepositoryHeadRejectsRepositoryWithoutCommits(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	head, err := repository.Head(context.Background())

	if err == nil {
		t.Fatal("expected HEAD resolution to fail")
	}

	if head != "" {
		t.Errorf("expected empty HEAD, got %q", head)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected an exec.ExitError, got %T", err)
	}
}

func TestRepositoryIsShallowReturnsFalseForCompleteRepository(t *testing.T) {
	t.Parallel()

	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	shallow, err := repository.IsShallow(context.Background())
	if err != nil {
		t.Fatalf("unable to inspect repository: %v", err)
	}

	if shallow {
		t.Error("expected a complete repository")
	}
}

func TestRepositoryIsShallowDetectsShallowClone(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")
	createTestCommit(t, repository, "Second commit")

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
		t.Fatalf("unable to inspect shallow clone: %v", err)
	}

	if !shallow {
		t.Error("expected a shallow repository")
	}
}

func TestRepositoryIsShallowRejectsNonGitDirectory(t *testing.T) {
	t.Parallel()

	repository := NewRepository(t.TempDir())

	shallow, err := repository.IsShallow(context.Background())

	if err == nil {
		t.Fatal("expected repository inspection to fail")
	}

	if shallow {
		t.Error("expected shallow to be false on failure")
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected an exec.ExitError, got %T", err)
	}
}
