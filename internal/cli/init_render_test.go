package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestInitPreviewPropagatesWriteErrors verifies that output
// failures produce an unsuccessful exit code and a diagnostic
// across all supported preview formats.
func TestInitPreviewPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ui   display
		opts options
	}{
		{
			name: "plain text",
			opts: options{dryRun: true, plain: true},
		},
		{
			name: "rich text",
			ui:   display{rich: true},
			opts: options{dryRun: true},
		},
		{
			name: "compact JSON",
			opts: options{dryRun: true, json: true},
		},
		{
			name: "pretty JSON",
			opts: options{
				dryRun: true,
				json:   true,
				pretty: true,
			},
		},
		{
			name: "colored pretty JSON",
			ui:   display{color: true},
			opts: options{
				dryRun: true,
				json:   true,
				pretty: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr strings.Builder

			cmd := newPackageCommand(
				tt.ui,
				t.TempDir(),
				"core",
				failingOutputWriter{
					err: errors.New("simulated output failure"),
				},
				&stderr,
				tt.opts,
			)

			cmd.status = distribution.NotInitialized

			cmd.snapshot.Commit = strings.Repeat("a", 40)
			cmd.snapshot.Branch = "main"

			cmd.result = report{
				Package: "core",
				Source:  "packages/core",
				Branch:  "main",
				Local:   cmd.snapshot.Commit,
			}

			code := cmd.renderInitializationPreview()

			if code != exitFailure {
				t.Errorf(
					"expected exit failure, got %d",
					code,
				)
			}

			if !strings.Contains(
				stderr.String(),
				"unable to write initialization preview",
			) {
				t.Errorf(
					"unexpected diagnostic: %q",
					stderr.String(),
				)
			}
		})
	}
}

// TestInitPreviewRejectsCanceledContext verifies that a canceled
// initialization stops before configuration loading, extraction
// or remote inspection.
func TestInitPreviewRejectsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stdout strings.Builder
	var stderr strings.Builder

	cmd := newPackageCommand(
		display{},
		t.TempDir(),
		"core",
		&stdout,
		&stderr,
		options{dryRun: true},
	)

	code := cmd.previewInitialization(ctx)

	if code != exitInterrupted {
		t.Errorf(
			"expected interrupted exit code %d, got %d",
			exitInterrupted,
			code,
		)
	}

	if stdout.Len() != 0 {
		t.Errorf("unexpected output: %q", stdout.String())
	}
}
