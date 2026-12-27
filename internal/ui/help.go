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

		label := colorize(entry.Label, BrandColor, color)

		line := indentation + label + padding + entry.Description

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

// RenderHelpSection renders a help section with a semantic
// heading followed by a list of aligned help entries.
//
// Empty sections produce no output. The caller is responsible
// for managing spacing between consecutive sections.
//
// The returned string does not contain a trailing newline.
func RenderHelpSection(
	title string,
	entries []HelpEntry,
	color bool,
) string {
	if len(entries) == 0 {
		return ""
	}

	heading := RenderHelpTitle(title, color)

	content := RenderHelpEntries(entries, color)

	return heading + "\n" + content
}

// RenderHelpHeader renders the application name and build version
// using the NomadeDist brand and muted colors.
//
// When colors are disabled, the header remains plain text.
func RenderHelpHeader(version string, color bool) string {
	brand := colorize("NomadeDist", BrandColor, color)

	buildVersion := colorize(version, MutedColor, color)

	return brand + " " + buildVersion
}

// RenderHelpTitle renders a help section title using the shared
// heading color and appends the section delimiter.
//
// Callers must provide the title without a trailing colon.
func RenderHelpTitle(title string, color bool) string {
	return colorize(title+":", HeadingColor, color)
}
