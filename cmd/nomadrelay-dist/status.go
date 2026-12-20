package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

const configurationFile = "nomadrelay-dist.json"

// runPackage inspects one immutable extraction for status or preparation.
func (ui display) runPackage(
	ctx context.Context,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	start := time.Now()
	if ui.rich {
		fmt.Fprintln(stderr, "NomadRelay Dist")
	}

	path := filepath.Join(directory, configurationFile)

	finish := ui.startStep(ctx, stderr, "Loading configuration")
	configuration, err := config.Load(path)
	finish("Configuration loaded", err)
	if err != nil {
		fmt.Fprintln(stderr, err)

		return exitFailure
	}

	finish = ui.startStep(ctx, stderr, "Resolving package")
	pkg, err := configuration.Package(packageName)
	finish("Package resolved", err)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %q\n", err, packageName)

		return exitFailure
	}

	repository := git.NewRepository(directory)

	finish = ui.startStep(ctx, stderr, "Extracting package")
	extractedCommit, cached, err := repository.ExtractSubtree(
		ctx,
		"HEAD",
		pkg.Prefix(),
	)
	message := "Package extracted"
	if cached {
		message = "Package extracted from cache"
	}
	finish(message, err)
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

	finish = ui.startStep(ctx, stderr, "Inspecting distribution")
	status, target, err := inspector.InspectRemoteWithCommit(
		ctx,
		extractedCommit,
		pkg.Remote(),
		pkg.Branch(),
	)
	finish("Distribution inspected", err)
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

	result := report{
		Package: packageName,
		Source:  pkg.Prefix(),
		Remote:  remoteLabel(pkg.Remote()),
		Branch:  pkg.Branch(),
		Local:   extractedCommit,
		Target:  target,
		Cached:  cached,
	}
	if ui.rich || opts.json || opts.verbose {
		finish = ui.startStep(ctx, stderr, "Counting commits")
		result.Ahead, result.Behind, err = repository.CountDifferences(ctx, extractedCommit, target)
		finish("Commits counted", err)
		if err != nil {
			if code, handled := reportContextError(err, stderr); handled {
				return code
			}
			fmt.Fprintf(stderr, "count commits: %v\n", err)
			return exitFailure
		}
	}
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}
	if opts.prepare {
		create, err := status.ShouldPrepare()
		if err != nil {
			fmt.Fprintf(stderr, "package %q: %v\n", packageName, err)
			return exitFailure
		}
		if create {
			finish = ui.startStep(ctx, stderr, "Preparing local reference")
			result.Ref, err = repository.CreatePreparedRef(ctx, packageName, extractedCommit)
			finish("Local reference prepared", err)
			if err != nil {
				if code, handled := reportContextError(err, stderr); handled {
					return code
				}
				fmt.Fprintf(stderr, "prepare package %q: %v\n", packageName, err)
				return exitFailure
			}
		}
	}
	if opts.verbose {
		fmt.Fprintf(stderr, "local=%s remote=%s cache_hit=%t ahead=%d behind=%d\n",
			extractedCommit, target, cached, result.Ahead, result.Behind)
	}
	if err := ui.render(stdout, opts, result, status, time.Since(start)); err != nil {
		fmt.Fprintf(stderr, "write status: %v\n", err)
		return exitFailure
	}

	return exitSuccess
}
