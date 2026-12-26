package cli

import (
	"context"
	"errors"
	"reflect"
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

// TestInitRichPreviewDisplaysInitializationPlan verifies that
// interactive previews identify the package, destination,
// extracted commit and intended operation without publishing.
func TestInitRichPreviewDisplaysInitializationPlan(t *testing.T) {
	t.Parallel()

	var stdout strings.Builder
	var stderr strings.Builder

	cmd := newPackageCommand(
		display{rich: true},
		t.TempDir(),
		"toolkit",
		&stdout,
		&stderr,
		options{dryRun: true},
	)

	cmd.status = distribution.NotInitialized

	cmd.snapshot.Name = "toolkit"
	cmd.snapshot.Branch = "main"
	cmd.snapshot.Commit = "917d0cb01543519f2f5ea497b053082de9c081e6"

	cmd.result = report{
		Package: "toolkit",
		Source:  "packages/toolkit",
		Remote:  "github.com/Lakamark/nomad-relay-toolkit.git",
		Branch:  "main",
		Local:   cmd.snapshot.Commit,
	}

	code := cmd.renderInitializationPreview()

	if code != exitSuccess {
		t.Fatalf(
			"expected successful preview, got %d: %s",
			code,
			stderr.String(),
		)
	}

	got := stdout.String()

	for _, expected := range []string{
		"NomadeDist",
		"Distribution initialization",
		"toolkit",
		"○ not initialized",
		"PROPERTY",
		"VALUE",
		"Source",
		"packages/toolkit",
		"Repository",
		"github.com/Lakamark/nomad-relay-toolkit.git",
		"Branch",
		"main",
		"Commit",
		"917d0cb",
		"Remote",
		"Empty",
		"Action",
		"Create initial branch",
		"Dry run",
		"No changes published.",
		"✓ Initialization preview completed in",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf(
				"missing expected content %q:\n%s",
				expected,
				got,
			)
		}
	}

	for _, unexpected := range []string{
		"\x1b",
		"ahead",
		"behind",
		"✗ failed",
		"Type yes",
		"would initialize",
	} {
		if strings.Contains(got, unexpected) {
			t.Errorf(
				"unexpected content %q:\n%s",
				unexpected,
				got,
			)
		}
	}

	if stderr.Len() != 0 {
		t.Errorf("unexpected diagnostics: %q", stderr.String())
	}
}

// TestInitializationProperties verifies property ordering,
// abbreviated commit identifiers and optional repository labels.
func TestInitializationProperties(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
		want   [][]string
	}{
		{
			name:   "with repository label",
			remote: "github.com/Lakamark/nomad-relay-toolkit.git",
			want: [][]string{
				{"Source", "packages/toolkit"},
				{"Repository", "github.com/Lakamark/nomad-relay-toolkit.git"},
				{"Branch", "main"},
				{"Commit", "917d0cb"},
				{"Remote", "Empty"},
				{"Action", "Create initial branch"},
			},
		},
		{
			name: "without repository label",
			want: [][]string{
				{"Source", "packages/toolkit"},
				{"Branch", "main"},
				{"Commit", "917d0cb"},
				{"Remote", "Empty"},
				{"Action", "Create initial branch"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := report{
				Package: "toolkit",
				Source:  "packages/toolkit",
				Remote:  tt.remote,
				Branch:  "main",
				Local:   "917d0cb01543519f2f5ea497b053082de9c081e6",
			}

			got := initializationProperties(result)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"unexpected initialization properties\nwant: %#v\ngot:  %#v",
					tt.want,
					got,
				)
			}
		})
	}
}
