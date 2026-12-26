package ui

import (
	"slices"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// renderTable renders a shared terminal table with rounded
// borders, consistent spacing and optional semantic colors.
func renderTable(
	headers []string,
	rows [][]string,
	color bool,
	centeredColumns ...int,
) string {
	grid := table.New().
		Headers(headers...).
		Border(lipgloss.RoundedBorder()).
		StyleFunc(func(row, column int) lipgloss.Style {
			style := lipgloss.NewStyle().Padding(0, 1)

			if color && row == table.HeaderRow {
				style = style.Foreground(
					lipgloss.Color(HeadingColor),
				)
			}

			if row != table.HeaderRow && slices.Contains(centeredColumns, column) {
				style = style.AlignHorizontal(lipgloss.Center)
			}

			return style
		})

	if color {
		grid.BorderStyle(
			lipgloss.NewStyle().
				Foreground(lipgloss.Color(BorderColor)),
		)
	}

	grid.Rows(rows...)

	return lipgloss.NewStyle().
		MarginLeft(2).
		Render(grid.String())
}
