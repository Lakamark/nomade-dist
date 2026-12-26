package ui

import (
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

// TestRenderInitializationWarning verifies that initialization
// previews clearly distinguish simulations from real publications.
func TestRenderInitializationWarning(t *testing.T) {
	t.Parallel()

	const message = "Dry run — No changes published."

	tests := []struct {
		name  string
		color bool
		want  string
	}{
		{
			name: "without color",
			want: message,
		},
		{
			name:  "with warning color",
			color: true,
			want: lipgloss.NewStyle().
				Foreground(lipgloss.Color(WarningColor)).
				Render(message),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderInitializationWarning(tt.color)

			if got != tt.want {
				t.Errorf(
					"expected warning %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}

// TestRenderInitializationSummary verifies the completion
// indicator, elapsed duration and semantic terminal colors.
func TestRenderInitializationSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		color bool
		want  string
	}{
		{
			name: "without color",
			want: "✓ Initialization preview completed in 1.25s",
		},
		{
			name:  "with semantic colors",
			color: true,
			want: lipgloss.NewStyle().
				Foreground(lipgloss.Color(SuccessColor)).
				Render("✓") +
				" Initialization preview completed in " +
				lipgloss.NewStyle().
					Foreground(lipgloss.Color(MutedColor)).
					Render("1.25s"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderInitializationSummary(
				1250*time.Millisecond,
				tt.color,
			)

			if got != tt.want {
				t.Errorf(
					"expected summary %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}
