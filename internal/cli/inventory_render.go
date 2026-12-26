package cli

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// renderRichInventory writes the interactive package inventory
// using a borderless table with consistent column spacing.
func (ui display) renderRichInventory(
	out io.Writer,
	rows []item,
) error {
	inventory := table.New().
		Headers("PACKAGE", "SOURCE", "BRANCH", "PREPARED").
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		BorderHeader(false).
		BorderColumn(false).
		StyleFunc(func(_, column int) lipgloss.Style {
			style := lipgloss.NewStyle()

			if column > 0 {
				style = style.PaddingLeft(2)
			}

			return style
		})

	for _, row := range rows {
		inventory.Row(
			row.Package,
			printable(row.Source),
			printable(row.Branch),
			row.State,
		)
	}

	_, err := fmt.Fprintf(
		out,
		"\n  Package inventory\n\n%s\n",
		inventory.String(),
	)

	return err
}
