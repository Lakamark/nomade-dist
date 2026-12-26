package cli

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestRenderHeadingUsesBrandColor verifies that interactive
// headings apply the NomadeDist brand color when enabled.
func TestRenderHeadingUsesBrandColor(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: true,
	}

	heading := ui.renderHeading("Package inventory")

	expectedBrand := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#C084FC")).
		Render("NomadeDist")

	if !strings.Contains(heading, expectedBrand) {
		t.Errorf(
			"expected branded heading to contain %q, got %q",
			expectedBrand,
			heading,
		)
	}
}
