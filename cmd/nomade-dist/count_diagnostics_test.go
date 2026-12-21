package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestReportCountFailureProtectsDiagnostics(t *testing.T) {
	t.Parallel()

	const marker = "dt27-private-count"

	commandErr := &git.CommandError{
		Command: "rev-list",
		Err:     errors.New(marker),
	}

	tests := []struct {
		name     string
		err      error
		exitCode int
		expected string
	}{
		{
			name:     "Git command failure",
			err:      commandErr,
			exitCode: exitFailure,
			expected: "unable to count commits\n",
		},
		{
			name: "unexpected Git output",
			err: fmt.Errorf(
				"unexpected git rev-list counts: %q",
				marker,
			),
			exitCode: exitFailure,
			expected: "unable to count commits\n",
		},
		{
			name: "wrapped Git failure",
			err: fmt.Errorf(
				"count differences: %w",
				commandErr,
			),
			exitCode: exitFailure,
			expected: "unable to count commits\n",
		},
		{
			name: "interrupted Git command",
			err: &git.CommandError{
				Command: "rev-list",
				Err:     errors.Join(context.Canceled, errors.New(marker)),
			},
			exitCode: exitInterrupted,
			expected: "interrupted\n",
		},
		{
			name: "deadline exceeded",
			err: &git.CommandError{
				Command: "rev-list",
				Err:     errors.Join(context.DeadlineExceeded, errors.New(marker)),
			},
			exitCode: exitFailure,
			expected: "deadline exceeded\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			code := reportCountFailure(tt.err, &stderr)

			if code != tt.exitCode {
				t.Fatalf(
					"expected exit code %d, got %d",
					tt.exitCode,
					code,
				)
			}

			output := stderr.String()

			if strings.Contains(output, marker) {
				t.Error("sensitive commit count diagnostic exposed")
			}

			if output != tt.expected {
				t.Errorf(
					"expected safe diagnostic %q",
					tt.expected,
				)
			}
		})
	}
}
