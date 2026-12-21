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

// parsePackageOptions parses command-line arguments for a command
// that requires exactly one package name.
func parsePackageOptions(args []string) (string, options, bool) {
	return parseOptions(args, true)
}

// parseOptions parses shared command-line options.
//
// It rejects unknown flags, unexpected package names,
// repeated dry-run flags and incompatible output formats.
//
// The returned boolean indicates whether the arguments are valid.
func parseOptions(
	args []string,
	needsName bool,
) (string, options, bool) {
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

	validName := (name != "") == needsName
	validFormat := !(opts.json && opts.plain)

	return name, opts, validName && validFormat
}
