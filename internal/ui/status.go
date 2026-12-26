package ui

import (
	"fmt"
	"time"
)

// RenderStatusTable displays package properties using the shared
// table layout, borders and color palette.
func RenderStatusTable(rows [][]string, color bool) string {
	return renderTable(
		[]string{"PROPERTY", "VALUE"},
		rows,
		color,
	)
}

// RenderStatusCounters displays Git divergence counters.
// Positive ahead counts use the success color, while positive
// behind counts use the warning color. Zero counts remain muted.
func RenderStatusCounters(ahead, behind int, color bool) string {
	aheadColor := MutedColor
	behindColor := MutedColor

	if ahead > 0 {
		aheadColor = SuccessColor
	}

	if behind > 0 {
		behindColor = WarningColor
	}

	aheadLabel := colorize(
		fmt.Sprintf("↑ %d ahead", ahead),
		aheadColor,
		color,
	)

	behindLabel := colorize(
		fmt.Sprintf("↓ %d behind", behind),
		behindColor,
		color,
	)

	return aheadLabel + "    " + behindLabel
}

// RenderStatusSummary displays the successful completion
// of a package status inspection and its execution time.
func RenderStatusSummary(elapsed time.Duration, color bool) string {
	symbol := colorize("✓", SuccessColor, color)
	duration := formatDuration(elapsed, color)

	return symbol + " Status checked in " + duration
}
