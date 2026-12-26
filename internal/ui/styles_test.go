package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestRenderHeadingUsesBrandColor verifies that headings
// use the shared brand color when colors are enabled.
func TestRenderHeadingUsesBrandColor(t *testing.T) {
	t.Parallel()

	heading := RenderHeading("Package inventory", true)

	expectedBrand := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrandColor)).
		Render("NomadeDist")

	if !strings.Contains(heading, expectedBrand) {
		t.Errorf(
			"expected branded heading to contain %q, got %q",
			expectedBrand,
			heading,
		)
	}
}
