package cli

import "charm.land/lipgloss/v2"

// brandColor defines the primary NomadeDist identity color.
const brandColor = "#C084FC"

// renderHeading returns a branded heading shared by
// interactive command outputs.
func (ui display) renderHeading(title string) string {
	brand := "NomadeDist"

	if ui.color {
		brand = lipgloss.NewStyle().
			Foreground(lipgloss.Color(brandColor)).
			Render(brand)
	}

	return brand + "  ›  " + title
}
