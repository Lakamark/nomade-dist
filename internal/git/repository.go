package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const processWaitDelay = 500 * time.Millisecond

var (
	// ErrEmptyRevision indicates that a Git revision was not provided.
	ErrEmptyRevision = errors.New("git revision must not be empty")

	// ErrEmptyPrefix indicates that a subtree prefix was not provided.
	ErrEmptyPrefix = errors.New("subtree prefix must not be empty")
)

// Repository executes Git commands in a working directory.
type Repository struct {
	directory string
}

// NewRepository creates a Git repository command runner.
func NewRepository(directory string) *Repository {
	return &Repository{
		directory: directory,
	}
}

// Head returns the commit identifier currently referenced by HEAD.
func (r *Repository) Head(ctx context.Context) (string, error) {
	return r.Run(ctx, "rev-parse", "--verify", "HEAD^{commit}")
}

// IsShallow reports whether the repository has a shallow history.
func (r *Repository) IsShallow(ctx context.Context) (bool, error) {
	output, err := r.Run(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return false, err
	}

	switch output {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("unexpected shallow repository state: %q", output)
	}
}

// ResolveTree returns the tree identifier associated with a Git revision.
func (r *Repository) ResolveTree(
	ctx context.Context,
	revision string,
) (string, error) {
	return r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+"^{tree}",
	)
}

// ResolveSubtree returns the tree identifier of a directory
// within the specified Git revision.
func (r *Repository) ResolveSubtree(
	ctx context.Context,
	revision string,
	prefix string,
) (string, error) {
	if strings.TrimSpace(revision) == "" {
		return "", ErrEmptyRevision
	}

	if strings.TrimSpace(prefix) == "" {
		return "", ErrEmptyPrefix
	}

	object, err := r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+":"+prefix,
	)
	if err != nil {
		return "", err
	}

	return r.ResolveTree(ctx, object)
}

// Run executes a Git command and preserves its underlying errors.
func (r *Repository) Run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.directory
	cmd.WaitDelay = processWaitDelay

	output, err := cmd.Output()
	if err != nil {
		command := "unknown"

		if len(args) > 0 {
			command = args[0]
		}

		return "", &CommandError{
			Command: command,
			Err:     wrapCommandError(ctx, err),
		}
	}

	return strings.TrimSpace(string(output)), nil
}

// wrapCommandError preserves Git diagnostics and context errors.
func wrapCommandError(ctx context.Context, err error) error {
	var exitError *exec.ExitError

	if errors.As(err, &exitError) {
		message := strings.TrimSpace(string(exitError.Stderr))

		if message != "" {
			err = fmt.Errorf("%s: %w", message, err)
		}
	}

	if ctxErr := ctx.Err(); ctxErr != nil && !errors.Is(err, ctxErr) {
		return fmt.Errorf("%w: %w", ctxErr, err)
	}

	return err
}
