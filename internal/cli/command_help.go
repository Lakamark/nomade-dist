package cli

import (
	"fmt"
	"io"
	"strings"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// printCommandHelp writes command-specific documentation
// using the presentation capabilities of the current terminal.
//
// Command help remains available without Git access or
// package configuration.
func printCommandHelp(
	stdout io.Writer,
	stderr io.Writer,
	command string,
	syntax string,
) int {
	ui := detectDisplay(stdout, stderr, options{})

	var page string

	switch command {
	case "init":
		page = renderInitializationHelp(syntax, ui.color)

	default:
		page = fmt.Sprintf(
			"Usage: nomade-dist %s [--plain | --json [--pretty]] [--no-color] [--verbose]",
			syntax,
		)
	}

	if _, err := fmt.Fprintln(stdout, page); err != nil {
		writeDiagnostic(stderr, "unable to write command help")

		return exitFailure
	}

	return exitSuccess
}

// renderInitializationHelp assembles the documentation for
// the initial distribution of a package to an empty repository.
//
// Arguments, initialization options and output options share
// a common column width for consistent terminal alignment.
//
// Examples prioritize previews before interactive publication.
func renderInitializationHelp(syntax string, color bool) string {
	header := terminalui.RenderHelpHeader(version, color)

	description := "Initialize an empty remote repository."

	usage := terminalui.RenderHelpTitle("Usage", color) + "\n" +
		"  nomade-dist " + syntax

	groups := []terminalui.HelpSection{
		{
			Title:   "Arguments",
			Entries: initializationHelpArguments(),
		},
		{
			Title:   "Options",
			Entries: initializationHelpOptions(),
		},
		{
			Title:   "Output options",
			Entries: outputHelpOptions(),
		},
	}

	options := terminalui.RenderHelpSections(groups, color)

	examples := strings.Join([]string{
		terminalui.RenderHelpTitle("Examples", color),
		terminalui.RenderHelpExample("init", "logger --dry-run", color),
		terminalui.RenderHelpExample("init", "logger --dry-run --json --pretty", color),
		terminalui.RenderHelpExample("init", "logger", color),
	}, "\n")

	warning := terminalui.RenderHelpWarning([]string{
		"Initialization publishes the extracted package history.",
		"Deleted files and sensitive data may remain in past commits.",
		"Verify the destination and history before publishing.",
	}, color)

	footer := terminalui.RenderHelpFooter(
		`Run "nomade-dist --help" for general information.`,
		color,
	)

	sections := []string{
		header,
		description,
		usage,
		options,
		examples,
		warning,
		footer,
	}

	return strings.Join(sections, "\n\n")
}

// initializationHelpArguments describes the package identifier
// required to resolve the configured distribution destination.
func initializationHelpArguments() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "<package>",
			Description: "Package identifier from nomade-dist.json",
		},
	}
}

// initializationHelpOptions describes the mutually exclusive
// options for previewing or authorizing initial publication.
func initializationHelpOptions() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "--dry-run",
			Description: "Preview initialization without pushing",
		},
		{
			Label:       "--yes",
			Description: "Push the initial branch without confirmation",
		},
	}
}
