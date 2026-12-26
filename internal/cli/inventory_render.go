package cli

import (
	"fmt"
	"io"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// renderRichInventory prepares package data and writes the
// interactive inventory using the shared UI components.
func (ui display) renderRichInventory(
	out io.Writer,
	rows []item,
) error {
	cells := make([][]string, len(rows))

	for i, row := range rows {
		cells[i] = []string{
			row.Package,
			printable(row.Source),
			printable(row.Branch),
			terminalui.PreparationIndicator(printable(row.State), ui.color),
		}
	}

	_, err := fmt.Fprintf(
		out,
		"\n  %s\n\n%s\n",
		terminalui.RenderHeading("Package inventory", ui.color),
		terminalui.RenderInventoryTable(cells, ui.color),
	)

	return err
}

// renderRichDistributionStatus prepares and renders interactive
// inspection results for all configured packages.
//
// Successful and failed inspections are displayed together so
// that partial failures do not hide available package results.
func (ui display) renderRichDistributionStatus(
	out io.Writer,
	rows []item,
) error {
	cells := make([][]string, len(rows))

	for i, row := range rows {
		cells[i] = []string{
			printable(row.Package),
			printable(row.Branch),
			terminalui.InventoryStatusIndicator(
				row.Status,
				ui.color,
			),
			distributionStatusDetails(row),
		}
	}

	_, err := fmt.Fprintf(
		out,
		"\n  %s\n\n%s\n",
		terminalui.RenderHeading(
			"Distribution status",
			ui.color,
		),
		terminalui.RenderDistributionStatusTable(
			cells,
			ui.color,
		),
	)

	return err
}

// preparationIndicator returns a human-readable preparation
// state with a distinct symbol for interactive terminal output.
func (ui display) preparationIndicator(state string) string {
	switch state {
	case "yes":
		return "● Yes"
	case "no":
		return "○ No"
	case "incomplete":
		return "◐ Incomplete"
	default:
		return printable(state)
	}
}

// distributionStatusDetails returns the human-readable details
// associated with a package inspection.
//
// Inspection errors take precedence over informational messages.
// An uninitialized distribution is a valid inspection result
// and must not be represented as an error.
func distributionStatusDetails(row item) string {
	if row.Error != "" {
		return printable(row.Error)
	}

	if row.Status == distribution.NotInitialized.String() {
		return "Remote repository is empty"
	}

	return ""
}
