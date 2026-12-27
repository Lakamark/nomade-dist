package cli

import terminalui "github.com/Lakamark/nomade-dist/internal/ui"

// doctorHelp explains the scope of local checks so a successful report
// is not mistaken for permission to publish.
func doctorHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "Check Git, subtree, history, configuration and cache refs.\n" +
			"Remote permissions are not checked.",

		Examples: []helpExample{
			{Command: "doctor"},
			{Command: "doctor", Arguments: "--json --pretty"},
		},
	}
}

// listHelp distinguishes the local inventory from a remote status check.
func listHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "List configured packages and local preparations.\n" +
			"Use status to compare against remote branches.",

		Examples: []helpExample{
			{Command: "list"},
			{Command: "list", Arguments: "--json --pretty"},
		},
	}
}

// statusHelp documents the two mutually exclusive package selectors.
func statusHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "Compare committed package history with remote branches.",

		Arguments: []terminalui.HelpEntry{
			{
				Label:       "<package>",
				Description: "Use a package name or --all, never both",
			},
		},

		Options: []terminalui.HelpEntry{
			{
				Label:       "--all",
				Description: "Inspect all configured packages",
			},
		},

		Examples: []helpExample{
			{Command: "status", Arguments: "logger"},
			{Command: "status", Arguments: "--all"},
			{Command: "status", Arguments: "--all --json --pretty"},
		},
	}
}
