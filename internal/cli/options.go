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
	review  bool
	yes     bool
	all     bool
}

// argumentError describes a command-line validation failure.
// Raw arguments must never be written directly to diagnostics.
type argumentError struct {
	kind   argumentErrorKind
	option string
}

type argumentErrorKind uint8

const (
	invalidArguments argumentErrorKind = iota
	unknownOption
	conflictingOutputFormats
	conflictingPublishOptions
	conflictingPackageSelection
	duplicateOption
	unsupportedOption
)

// parseArguments parses shared command-line arguments independently
// of package selection requirements.
func parseArguments(args []string) (string, options, *argumentError) {
	var opts options
	var name string

	for _, arg := range args {
		switch arg {
		case "--dry-run":
			if opts.dryRun {
				return "", opts, &argumentError{
					kind:   duplicateOption,
					option: arg,
				}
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
			if strings.HasPrefix(arg, "-") {
				return "", opts, &argumentError{
					kind:   unknownOption,
					option: arg,
				}
			}

			if name != "" || arg == "" {
				return "", opts, &argumentError{kind: invalidArguments}
			}

			name = arg
		}
	}

	if opts.json && opts.plain {
		return "", opts, &argumentError{kind: conflictingOutputFormats}
	}

	return name, opts, nil
}
