package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

const configurationFile = "nomadrelay-dist.json"

// runStatus executes the distribution status command.
func runStatus(
	ctx context.Context,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	path := filepath.Join(directory, configurationFile)

	configuration, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)

		return exitFailure
	}

	pkg, err := configuration.Package(packageName)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %q\n", err, packageName)

		return exitFailure
	}

	repository := git.NewRepository(directory)

	extractedCommit, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		pkg.Prefix(),
	)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"extract package %q: %v\n",
			packageName,
			err,
		)

		return exitFailure
	}

	inspector := distribution.NewInspector(repository)

	status, err := inspector.InspectRemote(
		ctx,
		extractedCommit,
		pkg.Remote(),
		pkg.Branch(),
	)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"inspect package %q: %v\n",
			packageName,
			err,
		)

		return exitFailure
	}

	fmt.Fprintf(stdout, "%s: %s\n", packageName, status)

	return exitSuccess
}
