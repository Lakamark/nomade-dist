package ui

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

// colorize applies a foreground color to terminal text.
// When colors are disabled, the original text is returned
// without any ANSI escape sequences.
func colorize(text, foreground string, enabled bool) string {
	if !enabled {
		return text
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(foreground)).
		Render(text)
}

// formatDuration formats elapsed time in seconds with two
// decimal places and applies the shared muted color.
func formatDuration(elapsed time.Duration, color bool) string {
	text := fmt.Sprintf("%.2fs", elapsed.Seconds())

	return colorize(text, MutedColor, color)
}

// RenderHeading returns a branded heading shared by
// interactive command outputs.
func RenderHeading(title string, color bool) string {
	brand := colorize("NomadeDist", BrandColor, color)

	return brand + "  ›  " + title
}
