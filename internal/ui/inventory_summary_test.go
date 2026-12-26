package ui

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

// distributionSummaryCase defines the expected presentation
// of a distribution inspection summary.
type distributionSummaryCase struct {
	name       string
	total      int
	failed     int
	symbol     string
	message    string
	foreground string
}

// distributionSummaryCases covers successful inspections,
// partial failures and complete failures, including singular
// and plural package counts.
func distributionSummaryCases() []distributionSummaryCase {
	return []distributionSummaryCase{
		{
			name:       "single successful inspection",
			total:      1,
			symbol:     "✓",
			message:    "1 package inspected",
			foreground: SuccessColor,
		},
		{
			name:       "all inspections successful",
			total:      2,
			symbol:     "✓",
			message:    "All 2 packages inspected",
			foreground: SuccessColor,
		},
		{
			name:       "single partial failure",
			total:      2,
			failed:     1,
			symbol:     "⚠",
			message:    "1 of 2 packages inspected successfully",
			foreground: WarningColor,
		},
		{
			name:       "multiple partial failures",
			total:      5,
			failed:     2,
			symbol:     "⚠",
			message:    "3 of 5 packages inspected successfully",
			foreground: WarningColor,
		},
		{
			name:       "single failed inspection",
			total:      1,
			failed:     1,
			symbol:     "✗",
			message:    "1 package inspection failed",
			foreground: ErrorColor,
		},
		{
			name:       "all inspections failed",
			total:      3,
			failed:     3,
			symbol:     "✗",
			message:    "All 3 package inspections failed",
			foreground: ErrorColor,
		},
	}
}

// TestRenderDistributionStatusSummary verifies the exact
// summary wording, semantic indicators and elapsed duration
// when terminal colors are disabled.
func TestRenderDistributionStatusSummary(t *testing.T) {
	t.Parallel()

	elapsed := 1250 * time.Millisecond

	for _, tt := range distributionSummaryCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderDistributionStatusSummary(
				tt.total,
				tt.failed,
				elapsed,
				false,
			)

			want := tt.symbol + " " + tt.message + " in 1.25s"

			if got != want {
				t.Errorf(
					"unexpected distribution summary\nwant: %q\ngot:  %q",
					want,
					got,
				)
			}

			if strings.Contains(got, "\x1b[") {
				t.Error("unexpected ANSI escape sequence")
			}
		})
	}
}

// TestRenderDistributionStatusSummaryColors verifies that
// each inspection outcome uses its corresponding semantic
// foreground color and the shared muted duration style.
func TestRenderDistributionStatusSummaryColors(t *testing.T) {
	t.Parallel()

	elapsed := 1250 * time.Millisecond

	for _, tt := range distributionSummaryCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderDistributionStatusSummary(
				tt.total,
				tt.failed,
				elapsed,
				true,
			)

			symbol := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.foreground)).
				Render(tt.symbol)

			duration := lipgloss.NewStyle().
				Foreground(lipgloss.Color(MutedColor)).
				Render("1.25s")

			want := symbol + " " + tt.message + " in " + duration

			if got != want {
				t.Errorf(
					"unexpected colored summary\nwant: %q\ngot:  %q",
					want,
					got,
				)
			}
		})
	}
}
