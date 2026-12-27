package cli

import (
	"fmt"
	"io"
	"strings"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// printHelp writes the general application help page using
// the presentation capabilities of the current terminal.
//
// Help remains available outside a Git repository and does
// not require a package configuration file.
//
// Redirected output remains free of ANSI escape sequences.
func printHelp(stdout, stderr io.Writer) int {
	ui := detectDisplay(stdout, stderr, options{})

	page := renderHelpPage(version, ui.color)

	if _, err := fmt.Fprintln(stdout, page); err != nil {
		writeDiagnostic(stderr, "unable to write help")

		return exitFailure
	}

	return exitSuccess
}

// renderHelpPage assembles the general NomadeDist help page
// using the supplied build version and terminal color settings.
//
// Rendering does not require Git access, package configuration
// or an initialized repository.
func renderHelpPage(version string, color bool) string {
	header := terminalui.RenderHelpHeader(version, color)

	description := "Distribute packages from a Git monorepo."

	usage := terminalui.RenderHelpTitle("Usage", color) + "\n" +
		"  nomade-dist <command> [arguments] [options]"

	groups := []terminalui.HelpSection{
		{
			Title:   "Options",
			Entries: generalHelpOptions(),
		},
		{
			Title:   "Output options",
			Entries: outputHelpOptions(),
		},
		{
			Title:   "Inspection",
			Entries: inspectionHelpCommands(),
		},
		{
			Title:   "Distribution",
			Entries: distributionHelpCommands(),
		},
	}

	commands := terminalui.RenderHelpSections(groups, color)

	examples := strings.Join([]string{
		terminalui.RenderHelpTitle("Examples", color),
		terminalui.RenderHelpExample("list", "", color),
		terminalui.RenderHelpExample("status", "--all", color),
		terminalui.RenderHelpExample("init", "logger --dry-run", color),
		terminalui.RenderHelpExample("publish", "logger --dry-run", color),
	}, "\n")

	footer := terminalui.RenderHelpFooter(
		`Run "nomade-dist <command> --help" for more information.`,
		color,
	)

	sections := []string{
		header,
		description,
		usage,
		commands,
		examples,
		footer,
	}

	return strings.Join(sections, "\n\n")
}

// generalHelpOptions returns the application-level options
// available without selecting a distribution command.
func generalHelpOptions() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "-h, --help",
			Description: "Display help for a command",
		},
		{
			Label:       "--version",
			Description: "Display the application version",
		},
	}
}

// outputHelpOptions returns the presentation options supported
// by NomadeDist commands.
//
// Command-specific options are documented separately.
func outputHelpOptions() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "--plain",
			Description: "Use plain text output",
		},
		{
			Label:       "--json",
			Description: "Output results as JSON",
		},
		{
			Label:       "--pretty",
			Description: "Indent JSON output",
		},
		{
			Label:       "--no-color",
			Description: "Disable colored output",
		},
		{
			Label:       "--verbose",
			Description: "Display additional information",
		},
	}
}

// inspectionHelpCommands returns commands used to inspect
// the local environment, configured packages and their
// distribution status.
func inspectionHelpCommands() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "doctor",
			Description: "Check the local environment",
		},
		{
			Label:       "list",
			Description: "List configured packages and preparations",
		},
		{
			Label:       "status",
			Description: "Inspect package distribution status",
		},
	}
}

// distributionHelpCommands returns package distribution
// commands in workflow order, from initial publication
// through preparation, publication, review and cleanup.
func distributionHelpCommands() []terminalui.HelpEntry {
	return []terminalui.HelpEntry{
		{
			Label:       "init",
			Description: "Initialize an empty remote repository",
		},
		{
			Label:       "prepare",
			Description: "Prepare a package update locally",
		},
		{
			Label:       "publish",
			Description: "Publish a prepared update",
		},
		{
			Label:       "review",
			Description: "Create a branch for a pull request",
		},
		{
			Label:       "discard",
			Description: "Remove a local preparation",
		},
	}
}
