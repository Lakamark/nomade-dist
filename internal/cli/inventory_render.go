package cli

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// renderRichInventory writes the interactive package inventory
// using rounded borders and consistent cell spacing.
func (ui display) renderRichInventory(
	out io.Writer,
	rows []item,
) error {
	inventory := table.New().
		Headers("PACKAGE", "SOURCE", "BRANCH", "PREPARED").
		Border(lipgloss.RoundedBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			style := lipgloss.NewStyle().Padding(0, 1)

			if ui.color && row == table.HeaderRow {
				style = style.Foreground(lipgloss.Color(terminalui.HeadingColor))
			}

			return style
		})

	if ui.color {
		inventory.BorderStyle(
			lipgloss.NewStyle().
				Foreground(lipgloss.Color(terminalui.BorderColor)),
		)
	}

	for _, row := range rows {
		inventory.Row(
			row.Package,
			printable(row.Source),
			printable(row.Branch),
			ui.preparationIndicator(row.State),
		)
	}

	content := lipgloss.NewStyle().
		MarginLeft(2).
		Render(inventory.String())

	_, err := fmt.Fprintf(
		out,
		"\n  %s\n\n%s\n",
		terminalui.RenderHeading("Package inventory", ui.color),
		content,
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
