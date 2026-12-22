package cli

import (
	"fmt"
	"io"
)

// version identifies the current NomadeDist build.
//
// Release builds override this value through the Go linker
// using the -X flag. Local development builds default to dev.
var version = "dev"

// printVersion writes the current build version without
// accessing Git or loading package configuration.
func printVersion(stdout, stderr io.Writer) int {
	if _, err := fmt.Fprintf(stdout, "NomadeDist %s\n", version); err != nil {
		writeDiagnostic(stderr, "unable to write version")

		return exitFailure
	}

	return exitSuccess
}
