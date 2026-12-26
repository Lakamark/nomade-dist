package ui

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// RenderInventoryTable renders an interactive package inventory
// with rounded borders, consistent spacing and optional colors.
//
// Each row contains the package name, source, branch and
// preparation indicator, in that order.
func RenderInventoryTable(rows [][]string, color bool) string {
	inventory := table.New().
		Headers("PACKAGE", "SOURCE", "BRANCH", "PREPARED").
		Border(lipgloss.RoundedBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			style := lipgloss.NewStyle().Padding(0, 1)

			if color && row == table.HeaderRow {
				style = style.Foreground(lipgloss.Color(HeadingColor))
			}

			return style
		})

	if color {
		inventory.BorderStyle(
			lipgloss.NewStyle().
				Foreground(lipgloss.Color(BorderColor)),
		)
	}

	inventory.Rows(rows...)

	return lipgloss.NewStyle().
		MarginLeft(2).
		Render(inventory.String())
}

// PreparationIndicator returns a human-readable preparation
// state with a distinct symbol and optional semantic color.
func PreparationIndicator(state string, color bool) string {
	var label, foreground string

	switch state {
	case "yes":
		label = "● Yes"
		foreground = SuccessColor
	case "no":
		label = "○ No"
		foreground = MutedColor
	case "incomplete":
		label = "◐ Incomplete"
		foreground = WarningColor
	default:
		return state
	}

	if !color {
		return label
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(foreground)).
		Render(label)
}

// RenderInventorySummary formats the inventory completion
// message with an optional success color and muted duration.
func RenderInventorySummary(
	count string,
	elapsed float64,
	color bool,
) string {
	success := "✓"
	duration := fmt.Sprintf("%.2fs", elapsed)

	if color {
		success = lipgloss.NewStyle().
			Foreground(lipgloss.Color(SuccessColor)).
			Render(success)

		duration = lipgloss.NewStyle().
			Foreground(lipgloss.Color(MutedColor)).
			Render(duration)
	}

	return fmt.Sprintf("%s %s found in %s", success, count, duration)
}
