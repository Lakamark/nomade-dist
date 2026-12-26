package cli

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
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
		StyleFunc(func(_, _ int) lipgloss.Style {
			return lipgloss.NewStyle().Padding(0, 1)
		})

	for _, row := range rows {
		inventory.Row(
			row.Package,
			printable(row.Source),
			printable(row.Branch),
			row.State,
		)
	}

	content := lipgloss.NewStyle().
		MarginLeft(2).
		Render(inventory.String())

	_, err := fmt.Fprintf(
		out,
		"\n  %s\n\n%s\n",
		ui.renderHeading("Package inventory"),
		content,
	)

	return err
}
