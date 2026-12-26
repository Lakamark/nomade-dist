package cli

import (
	"bytes"
	"fmt"
	"time"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// renderRichInitializationPreview displays the proposed initial
// distribution without publishing any remote references.
//
// The complete report is assembled before writing to stdout
// to preserve consistent formatting and propagate write errors.
func (cmd *packageCommand) renderRichInitializationPreview() error {
	color := cmd.ui.color

	heading := terminalui.RenderHeading(
		"Distribution initialization",
		color,
	)

	label := terminalui.RenderStatusLabel(
		cmd.status,
		false,
		color,
	)

	table := terminalui.RenderStatusTable(
		initializationProperties(cmd.result),
		color,
	)

	warning := terminalui.RenderInitializationWarning(color)

	summary := terminalui.RenderInitializationSummary(
		time.Since(cmd.startedAt),
		color,
	)

	var buf bytes.Buffer

	fmt.Fprintf(&buf, "\n  %s\n\n", heading)

	fmt.Fprintf(
		&buf,
		"  %s  %s\n\n",
		printable(cmd.result.Package),
		label,
	)

	fmt.Fprintln(&buf, table)
	fmt.Fprintf(&buf, "\n  %s\n\n", warning)
	fmt.Fprintf(&buf, "  %s\n", summary)

	_, err := buf.WriteTo(cmd.stdout)

	return err
}

// initializationProperties builds the property rows describing
// the source package and its intended initial distribution.
//
// Repository labels are included only when a display-safe
// destination is available.
func initializationProperties(result report) [][]string {
	rows := [][]string{
		{"Source", printable(result.Source)},
	}

	if result.Remote != "" {
		rows = append(rows, []string{
			"Repository",
			printable(result.Remote),
		})
	}

	rows = append(rows,
		[]string{"Branch", printable(result.Branch)},
		[]string{"Commit", fmt.Sprintf("%.7s", result.Local)},
		[]string{"Remote", "Empty"},
		[]string{"Action", "Create initial branch"},
	)

	return rows
}
