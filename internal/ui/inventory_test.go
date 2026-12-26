package ui

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

// TestInventoryTableDisplaysUppercaseHeaders verifies that
// inventory column headings use uppercase labels.
func TestInventoryTableDisplaysUppercaseHeaders(t *testing.T) {
	t.Parallel()

	output := RenderInventoryTable(nil, false)

	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	for _, header := range headers {
		if !strings.Contains(output, header) {
			t.Errorf("missing inventory header %q", header)
		}
	}
}

// TestInventoryTableDisplaysRoundedBorders verifies that
// inventory tables use rounded outer corners.
func TestInventoryTableDisplaysRoundedBorders(t *testing.T) {
	t.Parallel()

	output := RenderInventoryTable(nil, false)

	corners := []string{"╭", "╮", "╰", "╯"}

	for _, corner := range corners {
		if !strings.Contains(output, corner) {
			t.Errorf("missing rounded border corner %q", corner)
		}
	}
}

// TestInventoryTableUsesBorderColor verifies that table
// borders use the shared border color.
func TestInventoryTableUsesBorderColor(t *testing.T) {
	t.Parallel()

	output := RenderInventoryTable(nil, true)

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BorderColor))

	corners := []string{"╭", "╮", "╰", "╯"}

	for _, corner := range corners {
		if !strings.Contains(output, style.Render(corner)) {
			t.Errorf("missing border color on corner %q", corner)
		}
	}
}

// TestInventoryTableUsesHeadingColor verifies that column
// headings use the shared heading color.
func TestInventoryTableUsesHeadingColor(t *testing.T) {
	t.Parallel()

	output := RenderInventoryTable(nil, true)

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(HeadingColor))

	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	for _, header := range headers {
		if !strings.Contains(output, style.Render(header)) {
			t.Errorf("missing heading color on column %q", header)
		}
	}
}

// TestPreparationIndicatorUsesStateColor verifies that each
// preparation indicator uses its semantic palette color.
func TestPreparationIndicatorUsesStateColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state string
		label string
		color string
	}{
		{"yes", "● Yes", SuccessColor},
		{"no", "○ No", MutedColor},
		{"incomplete", "◐ Incomplete", WarningColor},
	}

	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			t.Parallel()

			expected := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.color)).
				Render(tt.label)

			actual := PreparationIndicator(tt.state, true)

			if actual != expected {
				t.Errorf(
					"expected preparation indicator %q, got %q",
					expected,
					actual,
				)
			}
		})
	}
}

// TestRenderInventorySummary verifies that inventory summaries
// preserve their formatting with and without terminal colors.
func TestRenderInventorySummary(t *testing.T) {
	t.Parallel()

	success := lipgloss.NewStyle().
		Foreground(lipgloss.Color(SuccessColor)).
		Render("✓")

	duration := lipgloss.NewStyle().
		Foreground(lipgloss.Color(MutedColor)).
		Render("0.05s")

	tests := []struct {
		name     string
		color    bool
		expected string
	}{
		{
			name:     "without color",
			color:    false,
			expected: "✓ 2 packages found in 0.05s",
		},
		{
			name:     "with color",
			color:    true,
			expected: success + " 2 packages found in " + duration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			actual := RenderInventorySummary(
				"2 packages",
				50*time.Millisecond,
				tt.color,
			)

			if actual != tt.expected {
				t.Errorf(
					"expected summary %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}
