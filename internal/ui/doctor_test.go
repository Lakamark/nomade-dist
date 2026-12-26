package ui

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

// TestDoctorTableCentersStatusIndicators verifies that success
// and failure indicators are centered in the status column.
func TestDoctorTableCentersStatusIndicators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator string
	}{
		{"success", "✓"},
		{"failure", "✗"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rows := [][]string{
				{tt.indicator, "Git", "Available"},
			}

			output := RenderDoctorTable(rows, false)

			left := "│   " + tt.indicator + "    │"
			right := "│    " + tt.indicator + "   │"

			if !strings.Contains(output, left) &&
				!strings.Contains(output, right) {
				t.Errorf(
					"expected centered status indicator %q in %q",
					tt.indicator,
					output,
				)
			}
		})
	}
}

// TestDoctorIndicatorUsesSemanticColors verifies that diagnostic
// indicators use the shared success and error colors.
func TestDoctorIndicatorUsesSemanticColors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ok     bool
		symbol string
		color  string
	}{
		{"success", true, "✓", SuccessColor},
		{"failure", false, "✗", ErrorColor},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			expected := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.color)).
				Render(tt.symbol)

			actual := DoctorIndicator(tt.ok, true)

			if actual != expected {
				t.Errorf(
					"expected diagnostic indicator %q, got %q",
					expected,
					actual,
				)
			}
		})
	}
}

// TestRenderDoctorSummary verifies diagnostic summaries
// across successful, partially failed and fully failed checks.
func TestRenderDoctorSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		total    int
		failed   int
		expected string
	}{
		{
			name:     "all checks passed",
			total:    6,
			failed:   0,
			expected: "✓ All 6 checks passed in 0.08s",
		},
		{
			name:     "single failure",
			total:    6,
			failed:   1,
			expected: "✗ 1 of 6 checks failed in 0.08s",
		},
		{
			name:     "multiple failures",
			total:    6,
			failed:   3,
			expected: "✗ 3 of 6 checks failed in 0.08s",
		},
		{
			name:     "all checks failed",
			total:    6,
			failed:   6,
			expected: "✗ 6 of 6 checks failed in 0.08s",
		},
		{
			name:     "single check passed",
			total:    1,
			failed:   0,
			expected: "✓ 1 check passed in 0.08s",
		},
		{
			name:     "single check failed",
			total:    1,
			failed:   1,
			expected: "✗ 1 check failed in 0.08s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			actual := RenderDoctorSummary(
				tt.total,
				tt.failed,
				80*time.Millisecond,
				false,
			)

			if actual != tt.expected {
				t.Errorf(
					"expected diagnostic summary %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// TestRenderDoctorSummaryUsesSemanticColors verifies that
// diagnostic summaries use semantic status colors and a
// muted duration while preserving unstyled message text.
func TestRenderDoctorSummaryUsesSemanticColors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		failed  int
		symbol  string
		color   string
		message string
	}{
		{
			name:    "success",
			failed:  0,
			symbol:  "✓",
			color:   SuccessColor,
			message: "All 6 checks passed",
		},
		{
			name:    "failure",
			failed:  2,
			symbol:  "✗",
			color:   ErrorColor,
			message: "2 of 6 checks failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			indicator := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.color)).
				Render(tt.symbol)

			duration := lipgloss.NewStyle().
				Foreground(lipgloss.Color(MutedColor)).
				Render("0.08s")

			expected := indicator + " " + tt.message + " in " + duration

			actual := RenderDoctorSummary(6, tt.failed, 80*time.Millisecond, true)

			if actual != expected {
				t.Errorf(
					"expected colored summary %q, got %q",
					expected,
					actual,
				)
			}
		})
	}
}
