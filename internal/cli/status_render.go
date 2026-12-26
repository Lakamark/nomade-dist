package cli

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// renderRichStatus displays the interactive package status,
// including its properties, divergence counters and execution time.
func (d display) renderRichStatus(
	w io.Writer,
	result report,
	status distribution.Status,
	elapsed time.Duration,
) error {
	heading := terminalui.RenderHeading("Package status", d.color)
	label := d.statusLabel(result, status)

	table := terminalui.RenderStatusTable(
		statusProperties(result),
		d.color,
	)

	counters := terminalui.RenderStatusCounters(
		result.Ahead,
		result.Behind,
		d.color,
	)

	summary := terminalui.RenderStatusSummary(elapsed, d.color)

	var buf bytes.Buffer

	fmt.Fprintf(&buf, "\n  %s\n\n", heading)
	fmt.Fprintf(&buf, "  %s  %s\n\n", printable(result.Package), label)
	fmt.Fprintln(&buf, table)
	fmt.Fprintf(&buf, "\n  %s\n\n", counters)
	fmt.Fprintf(&buf, "  %s\n", summary)

	_, err := buf.WriteTo(w)

	return err
}

// statusLabel distinguishes identical revisions from identical
// package contents with different Git histories.
func (d display) statusLabel(
	result report,
	status distribution.Status,
) string {
	contentOnly := status == distribution.UpToDate &&
		result.Local != "" &&
		result.Target != "" &&
		result.Local != result.Target

	return terminalui.RenderStatusLabel(
		status,
		contentOnly,
		d.color,
	)
}

// statusProperties builds the property rows displayed in the
// interactive status table without modifying the original report.
func statusProperties(result report) [][]string {
	rows := [][]string{
		{"Source", printable(result.Source)},
	}

	if result.Remote != "" {
		rows = append(rows, []string{
			"Repository", printable(result.Remote),
		})
	}

	rows = append(rows,
		[]string{"Branch", printable(result.Branch)},
		[]string{"Local", fmt.Sprintf("%.7s", result.Local)},
		[]string{"Remote", fmt.Sprintf("%.7s", result.Target)},
	)

	if result.Ref != "" {
		rows = append(rows, []string{
			"Ref", printable(result.Ref),
		})
	}

	return rows
}
