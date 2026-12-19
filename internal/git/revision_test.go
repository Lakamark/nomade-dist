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

func TestRepositoryResolveCommitReturnsCommitIdentifier(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	expected, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		revision string
	}{
		{"HEAD", "HEAD"},
		{"branch", "main"},
		{"commit identifier", expected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := repository.ResolveCommit(ctx, tt.revision)
			if err != nil {
				t.Fatalf("unable to resolve commit: %v", err)
			}

			if actual != expected {
				t.Errorf("expected %s, got %s", expected, actual)
			}
		})
	}
}

func TestRepositoryResolveCommitRejectsEmptyRevisions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	tests := []struct {
		name     string
		revision string
	}{
		{"empty revision", ""},
		{"spaces", "   "},
		{"tabs", "\t"},
		{"mixed whitespace", " \t\n "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commit, err := repository.ResolveCommit(ctx, tt.revision)

			if !errors.Is(err, ErrEmptyRevision) {
				t.Fatalf("expected ErrEmptyRevision, got %v", err)
			}

			if commit != "" {
				t.Errorf("expected empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryResolveCommitRejectsUnknownRevision(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial commit")

	commit, err := repository.ResolveCommit(ctx, "unknown-revision")

	if err == nil {
		t.Fatal("expected an error for an unknown revision")
	}

	if commit != "" {
		t.Errorf("expected empty commit, got %q", commit)
	}

	var commandError *CommandError
	if !errors.As(err, &commandError) {
		t.Fatalf("expected CommandError, got %T", err)
	}

	if commandError.Command != "rev-parse" {
		t.Errorf("expected rev-parse, got %q", commandError.Command)
	}

	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("expected original Git exit error, got %T", err)
	}
}

func TestRepositoryResolveCommitRejectsNonCommitObjects(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	stageTestFile(t, repository, "README.md", "NomadRelay Dist")
	createTestCommit(t, repository, "Add documentation")

	tree, err := repository.ResolveTree(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	blob, err := repository.Run(
		ctx,
		"rev-parse",
		"--verify",
		"HEAD:README.md",
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		object string
	}{
		{"tree", tree},
		{"blob", blob},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commit, err := repository.ResolveCommit(ctx, tt.object)

			if err == nil {
				t.Fatal("expected a non-commit object to be rejected")
			}

			if commit != "" {
				t.Errorf("expected empty commit, got %q", commit)
			}

			var commandError *CommandError
			if !errors.As(err, &commandError) {
				t.Fatalf("expected CommandError, got %T", err)
			}
		})
	}
}

func TestRepositoryResolveCommitResolvesAnnotatedTag(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := newTestRepository(t)

	createTestCommit(t, repository, "Initial release")

	expected, err := repository.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}

	const tag = "v0.1.0-alpha.2"

	_, err = repository.Run(
		ctx,
		"-c", "user.name=NomadRelay Tests",
		"-c", "user.email=tests@example.com",
		"-c", "tag.gpgSign=false",
		"tag",
		"-a",
		tag,
		"-m", "Alpha release",
	)
	if err != nil {
		t.Fatalf("unable to create annotated tag: %v", err)
	}

	tagObject, err := repository.Run(
		ctx,
		"rev-parse",
		"--verify",
		"refs/tags/"+tag,
	)
	if err != nil {
		t.Fatal(err)
	}

	if tagObject == expected {
		t.Fatal("expected a distinct annotated tag object")
	}

	actual, err := repository.ResolveCommit(ctx, tag)
	if err != nil {
		t.Fatalf("unable to resolve annotated tag: %v", err)
	}

	if actual != expected {
		t.Errorf("expected commit %s, got %s", expected, actual)
	}
}
