package main

import (
	"fmt"
	"io"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
)

const configurationFile = "nomadrelay-dist.json"

// runStatus executes the distribution status command.
func runStatus(
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	configuration, err := config.Load(configurationFile)
	if err != nil {
		fmt.Fprintln(stderr, err)

		return exitFailure
	}

	_, err = configuration.Package(packageName)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %q\n", err, packageName)

		return exitFailure
	}

	fmt.Fprintln(stderr, "status command is not implemented")

	return exitFailure
}
