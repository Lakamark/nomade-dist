package cli

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestPackageCount verifies singular and plural package labels.
func TestPackageCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		count    int
		expected string
	}{
		{"zero", 0, "0 packages"},
		{"singular", 1, "1 package"},
		{"plural", 2, "2 packages"},
		{"multiple", 10, "10 packages"},
		{"large inventory", 101, "101 packages"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := packageCount(tt.count)

			if got != tt.expected {
				t.Errorf(
					"packageCount(%d) = %q, want %q",
					tt.count,
					got,
					tt.expected,
				)
			}
		})
	}
}

// TestCountCommitsSkipsUninitializedDistribution verifies that
// missing remote history never triggers commit comparison,
// regardless of the selected output format.
func TestCountCommitsSkipsUninitializedDistribution(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ui   display
		opts options
	}{
		{
			name: "plain output",
			opts: options{plain: true},
		},
		{
			name: "rich output",
			ui:   display{rich: true},
		},
		{
			name: "colored rich output",
			ui:   display{rich: true, color: true},
		},
		{
			name: "verbose output",
			opts: options{verbose: true},
		},
		{
			name: "compact JSON",
			opts: options{json: true},
		},
		{
			name: "pretty JSON",
			opts: options{json: true, pretty: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr strings.Builder

			// An intentionally uninitialized working directory
			// ensures that an unexpected Git comparison fails.
			cmd := newPackageCommand(
				tt.ui,
				t.TempDir(),
				"toolkit",
				io.Discard,
				&stderr,
				tt.opts,
			)

			cmd.status = distribution.NotInitialized
			cmd.snapshot.Commit = strings.Repeat("a", 40)
			cmd.result.Target = ""

			code := cmd.countCommits(context.Background())

			if code != exitSuccess {
				t.Errorf(
					"expected success, got exit code %d: %q",
					code,
					stderr.String(),
				)
			}

			if stderr.Len() != 0 {
				t.Errorf(
					"expected no progress or diagnostics, got %q",
					stderr.String(),
				)
			}

			if cmd.result.Ahead != 0 || cmd.result.Behind != 0 {
				t.Errorf(
					"unexpected divergence counters: ahead=%d behind=%d",
					cmd.result.Ahead,
					cmd.result.Behind,
				)
			}
		})
	}
}
