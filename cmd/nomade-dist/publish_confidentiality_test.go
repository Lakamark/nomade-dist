package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestPublishFailureProtectsGenericGitDiagnostics(t *testing.T) {
	t.Parallel()

	const marker = "dt27-private-publication"

	commandErr := &git.CommandError{
		Command: "rev-parse",
		Err:     errors.New(marker),
	}

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "direct Git error",
			err:  commandErr,
		},
		{
			name: "wrapped Git error",
			err: fmt.Errorf(
				"verify preparation: %w",
				commandErr,
			),
		},
		{
			name: "joined Git error",
			err: errors.Join(
				commandErr,
				errors.New("additional failure"),
			),
		},
		{
			name: "cleanup error",
			err: &git.CleanupError{
				Err: commandErr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			code := reportPublishFailure(tt.err, &stderr)

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			output := stderr.String()

			if strings.Contains(output, marker) {
				t.Error("sensitive publication diagnostic exposed")
			}

			if strings.TrimSpace(output) == "" {
				t.Error("expected a safe publication diagnostic")
			}
		})
	}
}
