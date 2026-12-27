package ui

import (
	"fmt"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/Lakamark/nomade-dist/internal/distribution"
)

func TestRenderStatusCounters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ahead  int
		behind int
		want   string
	}{
		{
			name: "up to date",
			want: "↑ 0 ahead    ↓ 0 behind",
		},
		{
			name:  "ahead",
			ahead: 2,
			want:  "↑ 2 ahead    ↓ 0 behind",
		},
		{
			name:   "behind",
			behind: 3,
			want:   "↑ 0 ahead    ↓ 3 behind",
		},
		{
			name:   "diverged",
			ahead:  2,
			behind: 1,
			want:   "↑ 2 ahead    ↓ 1 behind",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderStatusCounters(tt.ahead, tt.behind, false)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestRenderStatusCountersUsesSemanticColors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		ahead       int
		behind      int
		aheadColor  string
		behindColor string
	}{
		{
			name:        "up to date",
			aheadColor:  MutedColor,
			behindColor: MutedColor,
		},
		{
			name:        "ahead",
			ahead:       2,
			aheadColor:  SuccessColor,
			behindColor: MutedColor,
		},
		{
			name:        "behind",
			behind:      3,
			aheadColor:  MutedColor,
			behindColor: WarningColor,
		},
		{
			name:        "diverged",
			ahead:       2,
			behind:      1,
			aheadColor:  SuccessColor,
			behindColor: WarningColor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ahead := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.aheadColor)).
				Render(fmt.Sprintf("↑ %d ahead", tt.ahead))

			behind := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.behindColor)).
				Render(fmt.Sprintf("↓ %d behind", tt.behind))

			want := ahead + "    " + behind

			got := RenderStatusCounters(tt.ahead, tt.behind, true)

			if got != want {
				t.Errorf("expected %q, got %q", want, got)
			}
		})
	}
}

// TestRenderStatusSummary verifies the execution summary
// with and without terminal colors.
func TestRenderStatusSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		color bool
		want  string
	}{
		{
			name: "without color",
			want: "✓ Status checked in 1.25s",
		},
		{
			name:  "with color",
			color: true,
			want: lipgloss.NewStyle().
				Foreground(lipgloss.Color(SuccessColor)).
				Render("✓") +
				" Status checked in " +
				lipgloss.NewStyle().
					Foreground(lipgloss.Color(MutedColor)).
					Render("1.25s"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderStatusSummary(
				1250*time.Millisecond,
				tt.color,
			)

			if got != tt.want {
				t.Errorf(
					"expected status summary %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}

// TestRenderStatusLabel verifies status symbols, labels and
// semantic colors with and without terminal styling.
func TestRenderStatusLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		status      distribution.Status
		contentOnly bool
		label       string
		foreground  string
	}{
		{
			name:       "up to date",
			status:     distribution.UpToDate,
			label:      "✓ up to date",
			foreground: SuccessColor,
		},
		{
			name:        "content up to date",
			status:      distribution.UpToDate,
			contentOnly: true,
			label:       "✓ content up to date",
			foreground:  SuccessColor,
		},
		{
			name:       "update available",
			status:     distribution.UpdateAvailable,
			label:      "↑ update available",
			foreground: HeadingColor,
		},
		{
			name:       "distribution ahead",
			status:     distribution.DistributionAhead,
			label:      "↓ distribution ahead",
			foreground: WarningColor,
		},
		{
			name:       "diverged histories",
			status:     distribution.Diverged,
			label:      "↔ diverged histories",
			foreground: WarningColor,
		},
		{
			name:       "unrelated histories",
			status:     distribution.Unrelated,
			label:      "! unrelated histories",
			foreground: ErrorColor,
		},
		{
			name:       "unknown",
			status:     distribution.Unknown,
			label:      "? unknown",
			foreground: MutedColor,
		},
		{
			name:       "not initialized",
			status:     distribution.NotInitialized,
			label:      "○ not initialized",
			foreground: WarningColor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			t.Run("without color", func(t *testing.T) {
				t.Parallel()

				got := RenderStatusLabel(
					tt.status,
					tt.contentOnly,
					false,
				)

				if got != tt.label {
					t.Errorf(
						"expected plain status label %q, got %q",
						tt.label,
						got,
					)
				}
			})

			t.Run("with color", func(t *testing.T) {
				t.Parallel()

				want := lipgloss.NewStyle().
					Foreground(lipgloss.Color(tt.foreground)).
					Render(tt.label)

				got := RenderStatusLabel(
					tt.status,
					tt.contentOnly,
					true,
				)

				if got != want {
					t.Errorf(
						"expected colored status label %q, got %q",
						want,
						got,
					)
				}
			})
		})
	}
}
