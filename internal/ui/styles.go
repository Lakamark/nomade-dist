package ui

import "charm.land/lipgloss/v2"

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

// RenderHeading returns a branded heading shared by
// interactive command outputs.
func RenderHeading(title string, color bool) string {
	brand := colorize("NomadeDist", BrandColor, color)

	return brand + "  ›  " + title
}
