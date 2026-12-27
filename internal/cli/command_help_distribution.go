package cli

import terminalui "github.com/Lakamark/nomade-dist/internal/ui"

// initializationHelp describes the initial publication
// of an extracted package to an empty remote repository.
func initializationHelp() commandHelpDefinition {
	return commandHelpDefinition{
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
}

// publicationHelp describes the publication of an existing
// package preparation to its configured remote branch.
//
// Examples present preparation and preview operations before
// interactive publication.
func publicationHelp() commandHelpDefinition {
	return commandHelpDefinition{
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
}

// prepareHelp shows how to inspect an update before and after pinning it.
func prepareHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "Save an eligible update locally without pushing.\n" +
			"Existing preparations are preserved.",

		Arguments: packageHelpArguments(),

		Examples: []helpExample{
			{Command: "status", Arguments: "logger"},
			{Command: "prepare", Arguments: "logger"},
			{Command: "publish", Arguments: "logger --dry-run"},
		},
	}
}

// reviewHelp distinguishes pushing a review branch from opening a pull request.
func reviewHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "Create a separate remote branch for a pull request.\n" +
			"No local preparation is required.",

		Arguments: packageHelpArguments(),

		Options: []terminalui.HelpEntry{
			{
				Label:       "--dry-run",
				Description: "Preview the review branch without pushing",
			},
			{
				Label:       "--yes",
				Description: "Push the review branch without confirmation",
			},
		},

		Examples: []helpExample{
			{Command: "review", Arguments: "logger --dry-run"},
			{Command: "review", Arguments: "logger --dry-run --json --pretty"},
			{Command: "review", Arguments: "logger"},
		},

		Warnings: []string{
			"Review pushes a new branch and leaves the base unchanged.",
			"Verify the destination and history before confirming.",
			"Open the pull request separately.",
		},
	}
}

// discardHelp makes the immediate local change explicit before users run it.
func discardHelp() commandHelpDefinition {
	return commandHelpDefinition{
		Description: "Remove a local preparation without contacting the remote.",

		Arguments: []terminalui.HelpEntry{
			{
				Label:       "<package>",
				Description: "Package ID of the local preparation",
			},
		},

		Examples: []helpExample{
			{Command: "list"},
			{Command: "discard", Arguments: "logger"},
		},

		Warnings: []string{
			"Discard removes the local preparation immediately.",
			"There is no confirmation prompt.",
			"The remote branch is unchanged.",
		},
	}
}
