package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

func (ui display) runDiscard(
	ctx context.Context,
	directory, name string,
	stdout, stderr io.Writer,
	opts options,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	if ui.rich {
		fmt.Fprintln(stderr, "NomadRelay Dist")
	}
	finish := ui.startStep(ctx, stderr, "Discarding local preparation")
	commit, err := git.NewRepository(directory).DiscardPreparation(ctx, name)
	finish("Local preparation discarded", err)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}
		fmt.Fprintf(stderr, "discard: %v\n", err)
		return exitFailure
	}

	if opts.verbose {
		fmt.Fprintf(stderr, "discarded_commit=%s\n", commit)
	}
	switch {
	case opts.json:
		err = json.NewEncoder(stdout).Encode(map[string]string{
			"package":          name,
			"status":           "discarded",
			"discarded_commit": commit,
		})
	case ui.rich:
		_, err = fmt.Fprintf(stdout, "\n  %s  %s  %.7s\n", name, ui.paint("✓ discarded", "32"), commit)
	default:
		_, err = fmt.Fprintf(stdout, "%s: discarded\n", name)
	}
	if err != nil {
		fmt.Fprintf(stderr, "preparation discarded, but output failed: %v\n", err)
		return exitFailure
	}
	return exitSuccess
}
