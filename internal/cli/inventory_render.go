package cli

import (
	"fmt"
	"io"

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
