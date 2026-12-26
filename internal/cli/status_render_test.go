package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestRichStatusDisplaysExecutionSummary verifies that interactive
// status reports display a successful inspection summary.
func TestRichStatusDisplaysExecutionSummary(t *testing.T) {
	t.Parallel()

	d := display{
		rich:  true,
		color: false,
	}

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Local:   "abc123456789",
		Target:  "def567890123",
		Ahead:   2,
	}

	var out bytes.Buffer

	err := d.render(
		&out,
		options{},
		result,
		distribution.UpdateAvailable,
		time.Second,
	)
	if err != nil {
		t.Fatal(err)
	}

	output := out.String()
	want := "\n  ✓ Status checked in 1.00s\n"

	if !strings.HasSuffix(output, want) {
		t.Errorf("expected status summary %q in %q", want, output)
	}

	if strings.Contains(output, "Completed in") {
		t.Error("unexpected legacy completion message")
	}
}

// TestRichStatusDistinguishesIdenticalContent verifies that
// interactive status reports distinguish identical revisions
// from identical package contents with different histories.
func TestRichStatusDistinguishesIdenticalContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		local  string
		target string
		behind int
		want   string
	}{
		{
			name:   "identical revisions",
			local:  "e10d775",
			target: "e10d775",
			want:   "✓ up to date",
		},
		{
			name:   "identical content with different histories",
			local:  "e10d775",
			target: "c67d24b",
			behind: 11,
			want:   "✓ content up to date",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := display{
				rich: true,
			}

			result := report{
				Package: "core",
				Source:  "packages/core",
				Branch:  "main",
				Local:   tt.local,
				Target:  tt.target,
				Behind:  tt.behind,
			}

			var out bytes.Buffer

			err := d.render(
				&out,
				options{},
				result,
				distribution.UpToDate,
				time.Second,
			)
			if err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(out.String(), tt.want) {
				t.Errorf(
					"expected status label %q in %q",
					tt.want,
					out.String(),
				)
			}
		})
	}
}
