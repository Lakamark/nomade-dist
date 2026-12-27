package ui

import (
	"testing"

	"charm.land/lipgloss/v2"
)

// TestRenderHelpEntriesWithoutColor verifies that help entries
// align their descriptions using the longest label without
// introducing terminal escape sequences or table borders.
func TestRenderHelpEntriesWithoutColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "List configured packages",
		},
		{
			Label:       "status",
			Description: "Inspect package distribution status",
		},
		{
			Label:       "publish",
			Description: "Publish a prepared update",
		},
	}

	want := "  list     List configured packages\n" +
		"  status   Inspect package distribution status\n" +
		"  publish  Publish a prepared update"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("unexpected help entries:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// TestRenderHelpEntriesWithColor verifies that only labels
// receive the semantic foreground color while descriptions
// and column spacing remain unchanged.
func TestRenderHelpEntriesWithColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "List configured packages",
		},
		{
			Label:       "publish",
			Description: "Publish a prepared update",
		},
	}

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(SuccessColor))

	want := "  " + style.Render("list") + "     List configured packages\n" +
		"  " + style.Render("publish") + "  Publish a prepared update"

	got := RenderHelpEntries(entries, true)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpEntriesEmpty verifies that empty input
// produces no output, spacing or terminal escape sequences.
func TestRenderHelpEntriesEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []HelpEntry
		color   bool
	}{
		{
			name: "nil entries",
		},
		{
			name:    "empty entries",
			entries: []HelpEntry{},
		},
		{
			name:  "nil entries with color",
			color: true,
		},
		{
			name:    "empty entries with color",
			entries: []HelpEntry{},
			color:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpEntries(tt.entries, tt.color)

			if got != "" {
				t.Fatalf("expected empty output, got %q", got)
			}
		})
	}
}

// TestRenderHelpEntriesUnicode verifies that column alignment
// uses visible terminal cell widths instead of UTF-8 byte lengths.
func TestRenderHelpEntriesUnicode(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "ASCII label",
		},
		{
			Label:       "café",
			Description: "Accented label",
		},
		{
			Label:       "日本",
			Description: "Wide characters",
		},
		{
			Label:       "publish",
			Description: "Longest label",
		},
	}

	want := "  list     ASCII label\n" +
		"  café     Accented label\n" +
		"  日本     Wide characters\n" +
		"  publish  Longest label"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpEntriesSingleEntry verifies that a single
// entry preserves indentation and minimum column spacing
// without introducing a trailing newline.
func TestRenderHelpEntriesSingleEntry(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "doctor",
			Description: "Check the local environment",
		},
	}

	const want = "  doctor  Check the local environment"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
