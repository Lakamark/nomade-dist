package cli

import (
	"fmt"
	"io"
	"strings"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// commandHelpDefinition describes the command-specific content
// displayed by the shared help page renderer.
//
// Common presentation options, application branding and footer
// are supplied by the renderer.
type commandHelpDefinition struct {
	Description string
	Arguments   []terminalui.HelpEntry
	Options     []terminalui.HelpEntry
	Examples    []helpExample
	Warnings    []string
}

// helpExample describes a command invocation without embedding
// terminal formatting or executable presentation details.
type helpExample struct {
	Command   string
	Arguments string
}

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

	case "publish":
		page = renderPublicationHelp(syntax, ui.color)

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

// renderCommandHelpPage assembles a command-specific help page
// using the shared NomadeDist presentation components.
//
// Empty optional sections are omitted. All argument and option
// descriptions share the same dynamically calculated column width.
func renderCommandHelpPage(
	syntax string,
	definition commandHelpDefinition,
	color bool,
) string {
	header := terminalui.RenderHelpHeader(version, color)

	usage := terminalui.RenderHelpTitle("Usage", color) + "\n" +
		"  nomade-dist " + syntax

	groups := []terminalui.HelpSection{
		{
			Title:   "Arguments",
			Entries: definition.Arguments,
		},
		{
			Title:   "Options",
			Entries: definition.Options,
		},
		{
			Title:   "Output options",
			Entries: outputHelpOptions(),
		},
	}

	options := terminalui.RenderHelpSections(groups, color)

	sections := []string{
		header,
		definition.Description,
		usage,
		options,
	}

	if len(definition.Examples) > 0 {
		examples := renderCommandHelpExamples(
			definition.Examples,
			color,
		)

		sections = append(sections, examples)
	}

	if len(definition.Warnings) > 0 {
		warning := terminalui.RenderHelpWarning(
			definition.Warnings,
			color,
		)

		sections = append(sections, warning)
	}

	footer := terminalui.RenderHelpFooter(
		`Run "nomade-dist --help" for general information.`,
		color,
	)

	sections = append(sections, footer)

	return strings.Join(sections, "\n\n")
}

// renderCommandHelpExamples renders command examples in their
// declared order using the shared help presentation.
func renderCommandHelpExamples(
	examples []helpExample,
	color bool,
) string {
	if len(examples) == 0 {
		return ""
	}

	lines := make([]string, 0, len(examples)+1)

	lines = append(
		lines,
		terminalui.RenderHelpTitle("Examples", color),
	)

	for _, example := range examples {
		line := terminalui.RenderHelpExample(
			example.Command,
			example.Arguments,
			color,
		)

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

// packageHelpArguments describes the package identifier shared
// by commands operating on a configured distribution package.
func packageHelpArguments() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "<package>",
			Description: "Package identifier from nomade-dist.json",
		},
	}
}

// renderInitializationHelp describes the initial publication
// of an extracted package to an empty remote repository.
func renderInitializationHelp(syntax string, color bool) string {
	definition := commandHelpDefinition{
		Description: "Initialize an empty remote repository.",

		Arguments: packageHelpArguments(),

		Options: []terminalui.HelpEntry{
			{
				Label:       "--dry-run",
				Description: "Preview initialization without pushing",
			},
			{
				Label:       "--yes",
				Description: "Push the initial branch without confirmation",
			},
		},

		Examples: []helpExample{
			{
				Command:   "init",
				Arguments: "logger --dry-run",
			},
			{
				Command:   "init",
				Arguments: "logger --dry-run --json --pretty",
			},
			{
				Command:   "init",
				Arguments: "logger",
			},
		},

		Warnings: []string{
			"Initialization publishes the extracted package history.",
			"Deleted files and sensitive data may remain in past commits.",
			"Verify the destination and history before publishing.",
		},
	}

	return renderCommandHelpPage(syntax, definition, color)
}

// renderPublicationHelp describes the publication of an existing
// package preparation to its configured remote branch.
//
// Examples present preparation and preview operations before
// interactive publication.
func renderPublicationHelp(syntax string, color bool) string {
	definition := commandHelpDefinition{
		Description: "Publish a prepared package update.",

		Arguments: packageHelpArguments(),

		Options: []terminalui.HelpEntry{
			{
				Label:       "--dry-run",
				Description: "Preview publication without pushing",
			},
			{
				Label:       "--yes",
				Description: "Publish without interactive confirmation",
			},
		},

		Examples: []helpExample{
			{
				Command:   "prepare",
				Arguments: "logger",
			},
			{
				Command:   "publish",
				Arguments: "logger --dry-run",
			},
			{
				Command:   "publish",
				Arguments: "logger",
			},
		},

		Warnings: []string{
			"Publication updates the configured remote branch.",
			"Verify the prepared commit and destination before pushing.",
		},
	}

	return renderCommandHelpPage(syntax, definition, color)
}
