package cli

import (
	"context"
	"encoding/json"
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

// TestInspectionDiagnosticExplainsFetchTimeout verifies that
// bulk inspection distinguishes fetch timeouts from ordinary
// transport failures without exposing sensitive diagnostics.
func TestInspectionDiagnosticExplainsFetchTimeout(t *testing.T) {
	t.Parallel()

	const sensitive = "private-fetch-timeout-marker"

	err := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%s: %w",
			sensitive,
			context.DeadlineExceeded,
		),
	}

	actual := inspectionDiagnostic(err)

	if strings.Contains(actual, sensitive) {
		t.Fatal("sensitive fetch diagnostic exposed")
	}

	const expected = "Fetching the remote branch timed out. " +
		"Check your network connection and try again."

	if actual != expected {
		t.Fatalf(
			"expected diagnostic %q, got %q",
			expected,
			actual,
		)
	}
}

// TestInventoryItemPreservesFetchTimeoutDiagnostic verifies
// that bulk inspection exposes a safe timeout diagnostic in
// both the inventory item and its JSON representation.
func TestInventoryItemPreservesFetchTimeoutDiagnostic(t *testing.T) {
	t.Parallel()

	const sensitive = "private-inventory-timeout-marker"

	fetchErr := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%s: %w",
			sensitive,
			context.DeadlineExceeded,
		),
	}

	row := item{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
	}

	row.failInspection(fetchErr)

	const expected = "Fetching the remote branch timed out. " +
		"Check your network connection and try again."

	if row.Status != "failed" {
		t.Errorf("expected failed status, got %q", row.Status)
	}

	if row.Error != expected {
		t.Error("unexpected inventory timeout diagnostic")
	}

	data, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("marshal inventory item: %v", err)
	}

	if strings.Contains(string(data), sensitive) {
		t.Fatal("sensitive diagnostic exposed in JSON")
	}

	var result map[string]string

	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode inventory item: %v", err)
	}

	if result["package"] != "core" {
		t.Error("unexpected package identifier")
	}

	if result["source"] != "packages/core" {
		t.Error("unexpected package source")
	}

	if result["branch"] != "main" {
		t.Error("unexpected distribution branch")
	}

	if result["status"] != "failed" {
		t.Error("unexpected JSON status")
	}

	if result["error"] != expected {
		t.Error("unexpected JSON timeout diagnostic")
	}
}

// TestInspectionDiagnosticPreservesFetchTimeoutAndCleanupFailure
// verifies that bulk inspection preserves both failure categories
// without exposing underlying Git diagnostics.
func TestInspectionDiagnosticPreservesFetchTimeoutAndCleanupFailure(
	t *testing.T,
) {
	t.Parallel()

	const sensitive = "private-combined-network-marker"

	fetchErr := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%s: %w",
			sensitive,
			context.DeadlineExceeded,
		),
	}

	cleanupErr := &git.CleanupError{
		Err: errors.New("cleanup failure: " + sensitive),
	}

	err := errors.Join(fetchErr, cleanupErr)

	actual := inspectionDiagnostic(err)

	if strings.Contains(actual, sensitive) {
		t.Fatal("sensitive combined diagnostic exposed")
	}

	const expected = "Fetching the remote branch timed out. " +
		"Check your network connection and try again. " +
		"Temporary reference cleanup failed."

	if actual != expected {
		t.Fatalf(
			"expected diagnostic %q, got %q",
			expected,
			actual,
		)
	}
}
