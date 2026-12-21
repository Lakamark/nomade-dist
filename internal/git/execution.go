package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/Lakamark/nomade-dist/internal/job"
)

const processWaitDelay = 500 * time.Millisecond

// Run executes a Git command and preserves its underlying errors.
func (r *Repository) Run(
	ctx context.Context,
	args ...string,
) (string, error) {
	return r.runWithEnvironment(ctx, nil, args...)
}

// runWithEnvironment executes Git with additional environment
// variables scoped to the child process.
func (r *Repository) runWithEnvironment(
	ctx context.Context,
	environment []string,
	args ...string,
) (string, error) {
	return r.runWithInput(ctx, environment, "", args...)
}

func (r *Repository) runWithInput(ctx context.Context, environment []string, input string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.directory
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.WaitDelay = processWaitDelay

	if len(environment) > 0 {
		cmd.Env = append(cmd.Environ(), environment...)
	}

	output, err := job.Output(ctx, cmd)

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

// hasExitCode reports whether a Git command failed with
// the expected exit code without context cancellation.
func hasExitCode(ctx context.Context, err error, code int) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}

	var exitError *exec.ExitError

	return errors.As(err, &exitError) &&
		exitError.ExitCode() == code
}
