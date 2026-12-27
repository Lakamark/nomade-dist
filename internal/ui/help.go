package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// HelpEntry describes a single command, argument or option
// displayed in a command-line help section.
type HelpEntry struct {
	Label       string
	Description string
}

// RenderHelpEntries renders a borderless list of help entries.
//
// Labels are aligned using their visible terminal width so that
// descriptions start in the same column regardless of label length.
//
// The returned string does not contain a trailing newline.
func RenderHelpEntries(entries []HelpEntry, color bool) string {
	if len(entries) == 0 {
		return ""
	}

	const indentation = "  "
	const columnSpacing = 2

	maxWidth := 0

	for _, entry := range entries {
		width := lipgloss.Width(entry.Label)

		if width > maxWidth {
			maxWidth = width
		}
	}

	lines := make([]string, 0, len(entries))

	for _, entry := range entries {
		width := lipgloss.Width(entry.Label)
		padding := strings.Repeat(" ", maxWidth-width+columnSpacing)

		label := colorize(entry.Label, SuccessColor, color)

		line := indentation + label + padding + entry.Description

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}
