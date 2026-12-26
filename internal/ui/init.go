package ui

import "time"

// RenderInitializationWarning emphasizes that the initialization
// preview has not published any changes.
func RenderInitializationWarning(color bool) string {
	return colorize(
		"Dry run — No changes published.",
		WarningColor,
		color,
	)
}

// RenderInitializationSummary displays the successful completion
// of an initialization preview and its execution time.
func RenderInitializationSummary(
	elapsed time.Duration,
	color bool,
) string {
	symbol := colorize("✓", SuccessColor, color)
	duration := formatDuration(elapsed, color)

	return symbol + " Initialization preview completed in " + duration
}
