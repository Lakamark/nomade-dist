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

// TestRenderDistributionStatusTable verifies that the
// distribution table preserves its column headers, package
// information and diagnostic details.
func TestRenderDistributionStatusTable(t *testing.T) {
	t.Parallel()

	rows := [][]string{
		{"core", "main", "✓ up to date", ""},
		{"toolkit", "develop", "✗ failed", "inspection failed"},
	}

	output := RenderDistributionStatusTable(rows, false)

	expected := []string{
		"PACKAGE",
		"BRANCH",
		"STATUS",
		"DETAILS",
		"core",
		"main",
		"✓ up to date",
		"toolkit",
		"develop",
		"✗ failed",
		"inspection failed",
	}

	for _, fragment := range expected {
		if !strings.Contains(output, fragment) {
			t.Errorf("missing table content %q in:\n%s", fragment, output)
		}
	}

	if strings.Contains(output, "\x1b[") {
		t.Error("unexpected ANSI escape sequence")
	}
}

// TestRenderDistributionStatusTableUsesHeadingColor verifies
// that distribution headers use the shared heading palette.
func TestRenderDistributionStatusTableUsesHeadingColor(t *testing.T) {
	t.Parallel()

	rows := [][]string{
		{"core", "main", "✓ up to date", ""},
	}

	output := RenderDistributionStatusTable(rows, true)

	headers := []string{
		"PACKAGE",
		"BRANCH",
		"STATUS",
		"DETAILS",
	}

	for _, header := range headers {
		expected := lipgloss.NewStyle().
			Foreground(lipgloss.Color(HeadingColor)).
			Render(header)

		if !strings.Contains(output, expected) {
			t.Errorf("missing heading color on column %q", header)
		}
	}
}

// TestInventoryStatusIndicator verifies the conversion of
// inventory status strings into semantic terminal indicators.
//
// Unrecognized values must use the unknown status fallback.
func TestInventoryStatusIndicator(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     string
		want       string
		foreground string
	}{
		{
			name:       "up to date",
			status:     "up to date",
			want:       "✓ up to date",
			foreground: SuccessColor,
		},
		{
			name:       "update available",
			status:     "update available",
			want:       "↑ update available",
			foreground: HeadingColor,
		},
		{
			name:       "distribution ahead",
			status:     "distribution ahead",
			want:       "↓ distribution ahead",
			foreground: WarningColor,
		},
		{
			name:       "diverged histories",
			status:     "diverged histories",
			want:       "↔ diverged histories",
			foreground: WarningColor,
		},
		{
			name:       "unrelated histories",
			status:     "unrelated histories",
			want:       "! unrelated histories",
			foreground: ErrorColor,
		},
		{
			name:       "inspection failure",
			status:     "failed",
			want:       "✗ failed",
			foreground: ErrorColor,
		},
		{
			name:       "unknown status",
			status:     "unknown",
			want:       "? unknown",
			foreground: MutedColor,
		},
		{
			name:       "empty status",
			status:     "",
			want:       "? unknown",
			foreground: MutedColor,
		},
		{
			name:       "unsupported status",
			status:     "unexpected status",
			want:       "? unknown",
			foreground: MutedColor,
		},
		{
			name:       "unexpected terminal control sequence",
			status:     "\x1b[31minvalid",
			want:       "? unknown",
			foreground: MutedColor,
		},
		{
			name:       "not initialized",
			status:     "not initialized",
			want:       "○ not initialized",
			foreground: WarningColor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			plain := InventoryStatusIndicator(tt.status, false)

			if plain != tt.want {
				t.Errorf(
					"expected plain indicator %q, got %q",
					tt.want,
					plain,
				)
			}

			expected := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.foreground)).
				Render(tt.want)

			colored := InventoryStatusIndicator(tt.status, true)

			if colored != expected {
				t.Errorf(
					"expected colored indicator %q, got %q",
					expected,
					colored,
				)
			}
		})
	}
}

// TestPreparationIndicatorPreservesUnknownState verifies that
// an unrecognized preparation state is returned unchanged
// without introducing additional terminal styling.
func TestPreparationIndicatorPreservesUnknownState(t *testing.T) {
	t.Parallel()

	const state = "unexpected"

	for _, color := range []bool{false, true} {
		got := PreparationIndicator(state, color)

		if got != state {
			t.Errorf(
				"color=%t: expected %q, got %q",
				color,
				state,
				got,
			)
		}
	}
}
