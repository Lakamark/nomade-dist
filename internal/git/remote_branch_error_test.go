package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

func TestIsMissingRemoteBranchRecognizesMissingBranch(t *testing.T) {
	t.Parallel()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	_, err := local.FetchBranch(
		context.Background(),
		remote.directory,
		"main",
	)

	if err == nil {
		t.Fatal("expected a missing remote branch error")
	}

	if !IsMissingRemoteBranch(err, "main") {
		t.Fatalf("expected missing remote branch, got %v", err)
	}
}

func TestIsMissingRemoteBranchRecognizesWrappedError(t *testing.T) {
	t.Parallel()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	_, err := local.FetchBranch(
		context.Background(),
		remote.directory,
		"main",
	)

	if err == nil {
		t.Fatal("expected a missing remote branch error")
	}

	wrapped := fmt.Errorf("inspect distribution: %w", err)

	if !IsMissingRemoteBranch(wrapped, "main") {
		t.Fatalf("expected wrapped missing branch error, got %v", wrapped)
	}
}

func TestIsMissingRemoteBranchRejectsDifferentBranch(t *testing.T) {
	t.Parallel()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	_, err := local.FetchBranch(
		context.Background(),
		remote.directory,
		"main",
	)

	if err == nil {
		t.Fatal("expected a missing remote branch error")
	}

	for _, branch := range []string{
		"development",
		"mai",
		"main-old",
		"",
	} {
		if IsMissingRemoteBranch(err, branch) {
			t.Errorf("unexpected match for branch %q", branch)
		}
	}
}

func TestIsMissingRemoteBranchRejectsMissingRepository(t *testing.T) {
	t.Parallel()

	local := newTestRepository(t)
	remote := filepath.Join(t.TempDir(), "missing.git")

	_, err := local.FetchBranch(
		context.Background(),
		remote,
		"main",
	)

	if err == nil {
		t.Fatal("expected a missing repository error")
	}

	if IsMissingRemoteBranch(err, "main") {
		t.Fatal("an inaccessible repository must not match a missing branch")
	}
}

func TestIsMissingRemoteBranchPreservesCleanupFailure(t *testing.T) {
	t.Parallel()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	_, err := local.FetchBranch(
		context.Background(),
		remote.directory,
		"main",
	)

	if err == nil {
		t.Fatal("expected a missing remote branch error")
	}

	combined := errors.Join(
		err,
		&CleanupError{
			Err: errors.New("temporary reference cleanup failed"),
		},
	)

	if IsMissingRemoteBranch(combined, "main") {
		t.Fatal("a cleanup failure must not be masked")
	}
}

func TestIsMissingRemoteBranchRejectsUnrelatedErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "nil error",
			err:  nil,
		},
		{
			name: "generic error",
			err:  errors.New("unexpected failure"),
		},
		{
			name: "canceled context",
			err:  context.Canceled,
		},
		{
			name: "deadline exceeded",
			err:  context.DeadlineExceeded,
		},
		{
			name: "invalid branch",
			err:  ErrInvalidBranch,
		},
		{
			name: "invalid remote",
			err:  ErrInvalidRemote,
		},
		{
			name: "different Git command",
			err: &CommandError{
				Command: "push",
				Err:     errors.New("push failed"),
			},
		},
		{
			name: "fetch without exit error",
			err: &CommandError{
				Command: "fetch",
				Err:     errors.New("authentication failed"),
			},
		},
		{
			name: "misleading error message",
			err: errors.New(
				"fatal: couldn't find remote ref refs/heads/main",
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if IsMissingRemoteBranch(tt.err, "main") {
				t.Fatalf("unexpected missing branch detection: %v", tt.err)
			}
		})
	}
}
