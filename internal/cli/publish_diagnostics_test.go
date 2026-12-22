package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestPublishFailureDiagnostics(t *testing.T) {
	t.Parallel()

	const sensitive = "SENSITIVE_TEST_VALUE"

	tests := []struct {
		name       string
		diagnostic error
		cause      error
		wantCode   int
		want       []string
		forbidden  []string
	}{
		{
			name:       "interrupted verification",
			diagnostic: git.ErrPublishVerificationFailed,
			cause:      context.Canceled,
			wantCode:   exitInterrupted,
			want: []string{
				"interrupted",
				"push completed, remote verification failed",
			},
		},
		{
			name:       "sensitive interrupted verification",
			diagnostic: git.ErrPublishVerificationFailed,
			cause: fmt.Errorf(
				"remote diagnostic containing %s: %w",
				sensitive,
				context.Canceled,
			),
			wantCode: exitInterrupted,
			want: []string{
				"interrupted",
				"push completed, remote verification failed",
			},
		},
		{
			name:       "ordinary verification failure",
			diagnostic: git.ErrPublishVerificationFailed,
			cause:      errors.New("remote diagnostic: " + sensitive),
			wantCode:   exitFailure,
			want: []string{
				"push completed, remote verification failed",
			},
		},
		{
			name:       "remote verification fetch timeout",
			diagnostic: git.ErrPublishVerificationFailed,
			cause: &git.CommandError{
				Command: "fetch",
				Err: fmt.Errorf(
					"verification diagnostic containing %s: %w",
					sensitive,
					context.DeadlineExceeded,
				),
			},
			wantCode: exitFailure,
			want: []string{
				"Push completed, but remote verification timed out.",
				"The local preparation was preserved.",
				"Verify the remote branch before retrying.",
			},
			forbidden: []string{
				"deadline exceeded",
				"Push timed out.",
				"published and verified",
				"interrupted",
				"push completed, remote verification failed",
			},
		},
		{
			name:       "remote verification fetch timeout with cleanup failure",
			diagnostic: git.ErrPublishVerificationFailed,
			cause: errors.Join(
				&git.CommandError{
					Command: "fetch",
					Err: fmt.Errorf(
						"verification diagnostic containing %s: %w",
						sensitive,
						context.DeadlineExceeded,
					),
				},
				&git.CleanupError{
					Err: errors.New("cleanup diagnostic: " + sensitive),
				},
			),
			wantCode: exitFailure,
			want: []string{
				"Push completed, but remote verification timed out.",
				"The local preparation was preserved.",
				"Verify the remote branch before retrying.",
				"temporary reference cleanup failed",
			},
			forbidden: []string{
				"deadline exceeded",
				"Push timed out.",
				"published and verified",
				"interrupted",
			},
		},
		{
			name:       "verification deadline exceeded",
			diagnostic: git.ErrPublishVerificationFailed,
			cause:      context.DeadlineExceeded,
			wantCode:   exitFailure,
			want: []string{
				"deadline exceeded",
				"push completed, remote verification failed",
			},
		},
		{
			name:       "verification with cleanup failure",
			diagnostic: git.ErrPublishVerificationFailed,
			cause: errors.Join(
				context.DeadlineExceeded,
				&git.CleanupError{
					Err: errors.New("cleanup diagnostic: " + sensitive),
				},
			),
			wantCode: exitFailure,
			want: []string{
				"deadline exceeded",
				"push completed, remote verification failed",
				"temporary reference cleanup failed",
			},
		},
		{
			name:       "push timeout with uncertain outcome",
			diagnostic: git.ErrPublishUncertain,
			cause: &git.CommandError{
				Command: "-c",
				Err: fmt.Errorf(
					"push diagnostic containing %s: %w",
					sensitive,
					context.DeadlineExceeded,
				),
			},
			wantCode: exitFailure,
			want: []string{
				"Push timed out. The remote branch may have been updated.",
				"Verify the remote branch before retrying.",
			},
			forbidden: []string{
				"deadline exceeded",
				"push completed",
				"published and verified",
				"interrupted",
				"push failed or interrupted",
			},
		},
		{
			name:       "interrupted push with uncertain outcome",
			diagnostic: git.ErrPublishUncertain,
			cause: fmt.Errorf(
				"push diagnostic containing %s: %w",
				sensitive,
				context.Canceled,
			),
			wantCode: exitInterrupted,
			want: []string{
				"interrupted",
				"verify remote before retrying",
			},
			forbidden: []string{
				"push completed",
				"published and verified",
			},
		},
		{
			name:       "verified publication with cleanup failure",
			diagnostic: git.ErrPublishCleanupFailed,
			cause: fmt.Errorf(
				"cleanup diagnostic containing %s: %w",
				sensitive,
				context.Canceled,
			),
			wantCode: exitInterrupted,
			want: []string{
				"interrupted",
				"published and verified",
				"local cleanup failed",
			},
			forbidden: []string{
				"verify remote before retrying",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer

			err := fmt.Errorf("%w: %w", tt.diagnostic, tt.cause)

			code := reportPublishFailure(err, &stderr)

			if code != tt.wantCode {
				t.Fatalf(
					"expected exit code %d, got %d",
					tt.wantCode,
					code,
				)
			}

			output := stderr.String()

			if strings.Contains(output, sensitive) {
				t.Fatal("sensitive diagnostic exposed")
			}

			for _, expected := range tt.want {
				if !strings.Contains(output, expected) {
					t.Errorf("expected %q in %q", expected, output)
				}
			}

			for _, forbidden := range tt.forbidden {
				if strings.Contains(output, forbidden) {
					t.Errorf("unexpected %q in %q", forbidden, output)
				}
			}
		})
	}
}

func newPreparedPublicationFixture(
	t *testing.T,
) (*statusFixture, git.Preparation, string) {
	t.Helper()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial")
	first := f.extractPackage()
	f.createDistribution(first)

	f.commitPackage("Second", "Update")

	preparation := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: f.extractPackage(),
	}

	_, err := f.repository.CreatePreparedRef(
		context.Background(),
		preparation,
		first,
	)
	if err != nil {
		t.Fatal(err)
	}

	return f, preparation, first
}

func assertPublicationRecovery(
	t *testing.T,
	f *statusFixture,
	preparation git.Preparation,
	original string,
	expectedRemote string,
) {
	t.Helper()

	ctx := context.Background()

	actual, err := f.repository.Run(
		ctx,
		"--git-dir="+preparation.Remote,
		"rev-parse",
		"refs/heads/"+preparation.Branch,
	)
	if err != nil {
		t.Fatal(err)
	}

	if actual != expectedRemote {
		t.Errorf(
			"expected remote commit %s, got %s",
			expectedRemote,
			actual,
		)
	}

	target, err := f.repository.PreparedTarget(ctx, preparation)
	if err != nil {
		t.Fatalf("preparation was not preserved: %v", err)
	}

	if target != original {
		t.Errorf(
			"expected original target %s, got %s",
			original,
			target,
		)
	}
}

// installCleanupFailureHooks rejects preparation cleanup
// after the local repository starts a push.
func installCleanupFailureHooks(t *testing.T, f *statusFixture) {
	t.Helper()

	hooks := filepath.Join(f.directory, ".git", "hooks")

	if err := os.MkdirAll(hooks, 0700); err != nil {
		t.Fatal(err)
	}

	_, err := f.repository.Run(
		context.Background(),
		"config",
		"core.hooksPath",
		filepath.ToSlash(hooks),
	)
	if err != nil {
		t.Fatal(err)
	}

	scripts := map[string]string{
		"pre-push": `#!/bin/sh
touch .git/push-started
`,
		"reference-transaction": `#!/bin/sh
if [ "$1" != "prepared" ] || [ ! -f .git/push-started ]; then
    exit 0
fi

while read -r old new ref; do
    if [ "$ref" = "refs/nomadrelay/prepared/core" ]; then
        exit 1
    fi
done

exit 0
`,
	}

	for name, script := range scripts {
		path := filepath.Join(hooks, name)

		if err := os.WriteFile(path, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublishPreparedPreservesFailedVerification(t *testing.T) {
	t.Parallel()

	f, preparation, first := newPreparedPublicationFixture(t)
	ctx := context.Background()

	// Hide the branch from fetch while keeping push available.
	_, err := f.repository.Run(
		ctx,
		"--git-dir="+preparation.Remote,
		"config",
		"uploadpack.hideRefs",
		"refs/heads/main",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.repository.PublishPrepared(ctx, preparation, first)

	if !errors.Is(err, git.ErrPublishVerificationFailed) {
		t.Fatalf("expected verification failure, got %v", err)
	}

	assertPublicationRecovery(
		t, f, preparation, first, preparation.Commit,
	)
}

func TestPublishPreparedPreservesRejectedPush(t *testing.T) {
	t.Parallel()

	f, preparation, first := newPreparedPublicationFixture(t)
	ctx := context.Background()

	// Prevent updates to the destination branch.
	_, err := f.repository.Run(
		ctx,
		"--git-dir="+preparation.Remote,
		"config",
		"receive.hideRefs",
		"refs/heads/main",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.repository.PublishPrepared(ctx, preparation, first)

	if !errors.Is(err, git.ErrPublishUncertain) {
		t.Fatalf("expected uncertain push error, got %v", err)
	}

	assertPublicationRecovery(t, f, preparation, first, first)
}

func TestPublishPreparedPreservesFailedCleanup(t *testing.T) {
	t.Parallel()

	f, preparation, first := newPreparedPublicationFixture(t)

	installCleanupFailureHooks(t, f)

	err := f.repository.PublishPrepared(
		context.Background(),
		preparation,
		first,
	)

	if !errors.Is(err, git.ErrPublishCleanupFailed) {
		t.Fatalf("expected cleanup failure, got %v", err)
	}

	assertPublicationRecovery(
		t, f, preparation, first, preparation.Commit,
	)
}

func TestPublishFailureBeforePushCancellation(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer

	code := reportPublishFailure(context.Canceled, &stderr)

	if code != exitInterrupted {
		t.Fatalf("expected exit code %d, got %d", exitInterrupted, code)
	}

	if got := stderr.String(); got != "interrupted\n" {
		t.Fatalf("unexpected interruption diagnostic: %q", got)
	}
}
