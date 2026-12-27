package ui

import (
	"fmt"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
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

// RenderStatusLabel displays a distribution status using
// semantic indicators and the shared terminal color palette.
func RenderStatusLabel(
	status distribution.Status,
	contentOnly bool,
	color bool,
) string {
	symbol := "?"
	foreground := MutedColor
	label := status.String()

	switch status {
	case distribution.UpToDate:
		symbol = "✓"
		foreground = SuccessColor

		if contentOnly {
			label = "content up to date"
		}

	case distribution.NotInitialized:
		symbol = "○"
		foreground = WarningColor

	case distribution.UpdateAvailable:
		symbol = "↑"
		foreground = HeadingColor

	case distribution.DistributionAhead:
		symbol = "↓"
		foreground = WarningColor

	case distribution.Diverged:
		symbol = "↔"
		foreground = WarningColor

	case distribution.Unrelated:
		symbol = "!"
		foreground = ErrorColor
	}

	return colorize(symbol+" "+label, foreground, color)
}
