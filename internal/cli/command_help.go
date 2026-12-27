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

// commandHelp maps each command to its content builder. Only the requested
// page is constructed. The parser owns the usage syntax in commandSyntax.
var commandHelp = map[string]func() commandHelpDefinition{
	"discard": discardHelp,
	"doctor":  doctorHelp,
	"init":    initializationHelp,
	"list":    listHelp,
	"prepare": prepareHelp,
	"publish": publicationHelp,
	"review":  reviewHelp,
	"status":  statusHelp,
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
	build, ok := commandHelp[command]
	if !ok {
		writeDiagnostic(stderr, "command help unavailable")

		return exitFailure
	}

	ui := detectDisplay(stdout, stderr, options{})

	page := renderCommandHelpPage(syntax, build(), ui.color)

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
