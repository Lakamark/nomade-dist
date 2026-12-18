package git

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRepositoryRunsGitCommand(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	repository := NewRepository(directory)

	output, err := repository.Run(context.Background(), "--version")

	if err != nil {
		t.Fatalf("unexpected Git error: %v", err)
	}

	if !strings.HasPrefix(output, "git version ") {
		t.Errorf("unexpected Git version output: %q", output)
	}
}

func TestRepositoryRunsGitInConfiguredDirectory(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	repository := NewRepository(directory)

	_, err := repository.Run(
		context.Background(),
		"init",
		"--initial-branch=main",
	)

	if err != nil {
		t.Fatalf("unable to initialize repository: %v", err)
	}

	output, err := repository.Run(
		context.Background(),
		"rev-parse",
		"--show-toplevel",
	)

	if err != nil {
		t.Fatalf("unable to inspect repository: %v", err)
	}

	expected, err := os.Stat(directory)
	if err != nil {
		t.Fatalf("unable to inspect temporary directory: %v", err)
	}

	actual, err := os.Stat(output)
	if err != nil {
		t.Fatalf("unable to inspect Git working directory: %v", err)
	}

	if !os.SameFile(expected, actual) {
		t.Errorf("expected directory %q, got %q", directory, output)
	}
}

func TestRepositoryPreservesGitErrorOutput(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	repository := NewRepository(directory)

	output, err := repository.Run(
		context.Background(),
		"nomadrelay-invalid-command",
	)

	if err == nil {
		t.Fatal("expected Git command to fail")
	}

	if output != "" {
		t.Errorf("expected empty stdout, got %q", output)
	}

	if !strings.Contains(err.Error(), "nomadrelay-invalid-command") {
		t.Errorf("expected Git error output, got %q", err.Error())
	}
}

func TestRepositoryPreservesGitExitCode(t *testing.T) {
	t.Parallel()

	repository := NewRepository(t.TempDir())

	_, err := repository.Run(
		context.Background(),
		"nomadrelay-invalid-command",
	)

	if err == nil {
		t.Fatal("expected Git command to fail")
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected an exec.ExitError, got %T", err)
	}

	if exitError.ExitCode() == 0 {
		t.Error("expected a non-zero Git exit code")
	}
}

func TestRepositoryRejectsCancelledContext(t *testing.T) {
	t.Parallel()

	repository := NewRepository(t.TempDir())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	output, err := repository.Run(ctx, "--version")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if output != "" {
		t.Errorf("expected empty output, got %q", output)
	}
}

func TestRepositoryPreservesDeadlineExceeded(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("unable to create listener: %v", err)
	}

	defer listener.Close()

	connected := make(chan struct{})
	done := make(chan struct{})

	defer close(done)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}

		defer conn.Close()

		close(connected)

		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	}()

	repository := NewRepository(t.TempDir())

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)

	defer cancel()

	remote := "git://" + listener.Addr().String() + "/repository"

	_, err = repository.Run(ctx, "ls-remote", remote)

	select {
	case <-connected:
	default:
		t.Fatal("Git did not connect to the test server")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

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

func TestRepositoryWrapsGitFailureInCommandError(t *testing.T) {
	t.Parallel()

	repository := NewRepository(t.TempDir())

	_, err := repository.Run(
		context.Background(),
		"nomadrelay-invalid-command",
	)

	if err == nil {
		t.Fatal("expected Git command to fail")
	}

	var commandError *CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected a CommandError, got %T", err)
	}

	if commandError.Command != "nomadrelay-invalid-command" {
		t.Errorf("unexpected command %q", commandError.Command)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected an exec.ExitError, got %T", err)
	}

	if exitError.ExitCode() == 0 {
		t.Error("expected a non-zero Git exit code")
	}
}
