package cli

import (
	"strings"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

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

	generalOptions := terminalui.RenderHelpSection(
		"Options",
		generalHelpOptions(),
		color,
	)

	outputOptions := terminalui.RenderHelpSection(
		"Output options",
		outputHelpOptions(),
		color,
	)

	inspection := terminalui.RenderHelpSection(
		"Inspection",
		inspectionHelpCommands(),
		color,
	)

	distribution := terminalui.RenderHelpSection(
		"Distribution",
		distributionHelpCommands(),
		color,
	)

	examples := terminalui.RenderHelpTitle("Examples", color) + "\n" +
		"  nomade-dist list\n" +
		"  nomade-dist status --all\n" +
		"  nomade-dist init logger --dry-run\n" +
		"  nomade-dist publish logger --dry-run"

	footer := `Run "nomade-dist <command> --help" for more information.`

	sections := []string{
		header,
		description,
		usage,
		generalOptions,
		outputOptions,
		inspection,
		distribution,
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
