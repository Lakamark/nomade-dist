package ui

import "fmt"

// RenderInventoryTable renders the package inventory using
// the shared terminal table presentation.
func RenderInventoryTable(rows [][]string, color bool) string {
	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	return renderTable(headers, rows, color)
}

// PreparationIndicator returns a human-readable preparation
// state with a distinct symbol and optional semantic color.
func PreparationIndicator(state string, color bool) string {
	switch state {
	case "yes":
		return colorize("● Yes", SuccessColor, color)
	case "no":
		return colorize("○ No", MutedColor, color)
	case "incomplete":
		return colorize("◐ Incomplete", WarningColor, color)
	default:
		return state
	}
}

// RenderInventorySummary formats the inventory completion
// message with semantic success and duration colors.
func RenderInventorySummary(
	count string,
	elapsed float64,
	color bool,
) string {
	success := colorize("✓", SuccessColor, color)
	duration := colorize(
		fmt.Sprintf("%.2fs", elapsed),
		MutedColor,
		color,
	)

	return fmt.Sprintf("%s %s found in %s", success, count, duration)
}
