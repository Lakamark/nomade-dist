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
