package cli

import "strings"

// options contains command execution and presentation settings.
type options struct {
	// Output formatting.
	plain   bool
	verbose bool
	json    bool
	noColor bool

	// Package operations.
	prepare bool
	dryRun  bool
	publish bool
	yes     bool
	all     bool
}

// parseArguments parses shared command-line arguments independently
// of package selection requirements.
func parseArguments(args []string) (string, options, bool) {
	var opts options
	var name string

	for _, arg := range args {
		switch arg {
		case "--dry-run":
			if opts.dryRun {
				return "", opts, false
			}

			opts.dryRun = true

		case "--plain":
			opts.plain = true

		case "--no-color":
			opts.noColor = true

		case "--verbose":
			opts.verbose = true

		case "--json":
			opts.json = true

		default:
			if name != "" || arg == "" || strings.HasPrefix(arg, "-") {
				return "", opts, false
			}

			name = arg
		}
	}

	return name, opts, !(opts.json && opts.plain)
}
