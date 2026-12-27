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

// HelpSection groups related help entries under a common title.
//
// Multiple sections can share a dynamically calculated label
// width to maintain consistent description alignment.
type HelpSection struct {
	Title   string
	Entries []HelpEntry
}

// RenderHelpEntries renders a standalone list of help entries
// using the widest visible label in the supplied list.
func RenderHelpEntries(entries []HelpEntry, color bool) string {
	width := helpLabelWidth(entries)

	return renderHelpEntries(entries, width, color)
}

// RenderHelpSection renders a standalone help section using
// the widest visible label within that section.
func RenderHelpSection(
	title string,
	entries []HelpEntry,
	color bool,
) string {
	sections := []HelpSection{
		{
			Title:   title,
			Entries: entries,
		},
	}

	return RenderHelpSections(sections, color)
}

// RenderHelpSections renders related help sections using
// a shared label width calculated across all entries.
//
// Empty sections are omitted. Consecutive sections are
// separated by a single blank line without a trailing newline.
func RenderHelpSections(
	sections []HelpSection,
	color bool,
) string {
	labelWidth := 0

	for _, section := range sections {
		width := helpLabelWidth(section.Entries)

		if width > labelWidth {
			labelWidth = width
		}
	}

	rendered := make([]string, 0, len(sections))

	for _, section := range sections {
		if len(section.Entries) == 0 {
			continue
		}

		heading := RenderHelpTitle(section.Title, color)

		content := renderHelpEntries(
			section.Entries,
			labelWidth,
			color,
		)

		rendered = append(rendered, heading+"\n"+content)
	}

	return strings.Join(rendered, "\n\n")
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

// RenderHelpExample renders a command-line example using
// the NomadeDist brand color for the command name.
//
// The executable name, arguments and indentation retain
// the native terminal appearance.
func RenderHelpExample(
	command string,
	arguments string,
	color bool,
) string {
	label := colorize(command, BrandColor, color)

	example := "  nomade-dist " + label

	if arguments != "" {
		example += " " + arguments
	}

	return example
}

// RenderHelpFooter renders secondary guidance using the
// shared muted color without adding a trailing newline.
func RenderHelpFooter(message string, color bool) string {
	return colorize(message, MutedColor, color)
}

// RenderHelpWarning renders a warning section with a semantic
// heading and indented explanatory lines.
//
// Only the heading receives the warning color. Warning content
// retains the native terminal foreground for readability.
//
// Empty warning sections produce no output.
func RenderHelpWarning(lines []string, color bool) string {
	if len(lines) == 0 {
		return ""
	}

	heading := colorize("Warning:", WarningColor, color)

	content := make([]string, 0, len(lines))

	for _, line := range lines {
		content = append(content, "  "+line)
	}

	return heading + "\n" + strings.Join(content, "\n")
}

// helpLabelWidth returns the widest visible label across
// the supplied help entries, measured in terminal cells.
func helpLabelWidth(entries []HelpEntry) int {
	maxWidth := 0

	for _, entry := range entries {
		width := lipgloss.Width(entry.Label)

		if width > maxWidth {
			maxWidth = width
		}
	}

	return maxWidth
}

// renderHelpEntries renders help entries using a label width
// calculated by the caller to support shared column alignment.
func renderHelpEntries(
	entries []HelpEntry,
	labelWidth int,
	color bool,
) string {
	if len(entries) == 0 {
		return ""
	}

	const indentation = "  "
	const columnSpacing = 2

	lines := make([]string, 0, len(entries))

	for _, entry := range entries {
		width := lipgloss.Width(entry.Label)

		padding := strings.Repeat(
			" ",
			max(0, labelWidth-width)+columnSpacing,
		)

		label := colorize(entry.Label, BrandColor, color)

		line := indentation + label + padding + entry.Description

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}
