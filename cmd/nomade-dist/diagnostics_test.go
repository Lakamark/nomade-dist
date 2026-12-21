package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestInspectionDiagnosticPreservesSafeErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "shallow repository",
			err:  git.ErrShallowRepository,
		},
		{
			name: "subtree cache mismatch",
			err:  git.ErrSubtreeCacheMismatch,
		},
		{
			name: "unsupported remote protocol",
			err:  git.ErrUnsupportedRemoteProtocol,
		},
		{
			name: "invalid remote",
			err:  git.ErrInvalidRemote,
		},
		{
			name: "invalid branch",
			err:  git.ErrInvalidBranch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := fmt.Errorf(
				"private-diagnostic-marker: %w",
				tt.err,
			)

			actual := inspectionDiagnostic(err)
			expected := tt.err.Error()

			if actual != expected {
				t.Fatalf(
					"expected safe diagnostic %q",
					expected,
				)
			}
		})
	}
}

func TestInspectionDiagnosticProtectsGitCommands(t *testing.T) {
	t.Parallel()

	const marker = "private-git-diagnostic"

	tests := []struct {
		name     string
		command  string
		expected string
	}{
		{
			name:     "fetch",
			command:  "fetch",
			expected: "unable to fetch the remote branch",
		},
		{
			name:     "resolve revision",
			command:  "rev-parse",
			expected: "unable to resolve a Git revision",
		},
		{
			name:     "compare histories",
			command:  "merge-base",
			expected: "unable to compare Git histories",
		},
		{
			name:     "extract subtree",
			command:  "subtree",
			expected: "unable to extract the package history",
		},
		{
			name:     "unknown command",
			command:  "unknown-command",
			expected: "unable to inspect the package",
		},
		{
			name:     "sensitive command name",
			command:  marker,
			expected: "unable to inspect the package",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			commandErr := &git.CommandError{
				Command: tt.command,
				Err:     errors.New(marker),
			}

			err := fmt.Errorf(
				"private-wrapper: %w",
				commandErr,
			)

			actual := inspectionDiagnostic(err)

			if strings.Contains(actual, marker) {
				t.Fatal("sensitive Git diagnostic exposed")
			}

			if actual != tt.expected {
				t.Fatalf(
					"expected safe diagnostic %q",
					tt.expected,
				)
			}
		})
	}
}

func TestInspectionDiagnosticProtectsCleanupErrors(t *testing.T) {
	t.Parallel()

	const marker = "private-cleanup-diagnostic"

	commandErr := &git.CommandError{
		Command: "fetch",
		Err:     errors.New(marker),
	}

	cleanupErr := &git.CleanupError{
		Err: errors.New(marker),
	}

	err := errors.Join(commandErr, cleanupErr)

	actual := inspectionDiagnostic(err)

	const expected = "inspection failed, temporary reference cleanup failed"

	if strings.Contains(actual, marker) {
		t.Fatal("sensitive cleanup diagnostic exposed")
	}

	if actual != expected {
		t.Fatal("expected safe cleanup diagnostic")
	}
}

func TestInspectionDiagnosticProtectsUnknownErrors(t *testing.T) {
	t.Parallel()

	const marker = "private-unknown-diagnostic"

	err := errors.New(marker)

	actual := inspectionDiagnostic(err)

	const expected = "unable to inspect the package"

	if strings.Contains(actual, marker) {
		t.Fatal("sensitive unknown diagnostic exposed")
	}

	if actual != expected {
		t.Fatal("expected generic inspection diagnostic")
	}
}
