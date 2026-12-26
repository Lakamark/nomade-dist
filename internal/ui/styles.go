package ui

import "charm.land/lipgloss/v2"

// RenderHeading returns a branded heading for interactive
// command outputs, optionally applying the shared brand color.
func RenderHeading(title string, color bool) string {
	brand := "NomadeDist"

	if color {
		brand = lipgloss.NewStyle().
			Foreground(lipgloss.Color(BrandColor)).
			Render(brand)
	}

	return brand + "  ›  " + title
}
