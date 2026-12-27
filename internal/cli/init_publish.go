package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// publishInitialization confirms the exact snapshot inspected by the CLI.
// Revalidate local inputs after the prompt, even with automatic consent.
func (cmd *packageCommand) publishInitialization(ctx context.Context, in io.Reader) int {
	p := cmd.snapshot

	if !cmd.options.yes {
		label := remoteLabel(p.Remote)

		if label == "" {
			label = "configured repository (see nomade-dist.json)"
		}

		if _, err := fmt.Fprintf(cmd.stderr,
			"Create branch %s on %s for package %s at %s?\nType yes to continue: ",
			printable(p.Branch), printable(label), printable(p.Name), p.Commit); err != nil {
			return exitFailure
		}

		if err := readPublicationConsent(ctx, in); err != nil {
			if code, handled := reportContextError(err, cmd.stderr); handled {
				return code
			}

			writeDiagnostic(cmd.stderr, "Initialization canceled.")

			return exitFailure
		}
	}

	if err := recheckSource(ctx, cmd.repository, cmd.configPath, p); err != nil {
		if code, handled := reportContextError(err, cmd.stderr); handled {
			return code
		}

		writeDiagnostic(cmd.stderr, "Cannot confirm the source and configuration. Run init --dry-run again.")

		return exitFailure
	}

	finish := cmd.ui.startStep(ctx, cmd.stderr, "Creating and verifying branch")
	err := cmd.repository.InitializeDistribution(ctx, p)
	finish("", err)

	if err != nil {
		return cmd.initializationFailure(err)
	}

	return cmd.renderInitializedBranch()
}

// initializationFailure distinguishes rejected plans from uncertain writes.
// An interrupted push can succeed remotely even if Git reports an error.
func (cmd *packageCommand) initializationFailure(err error) int {
	uncertain := errors.Is(err, git.ErrPublishUncertain) || errors.Is(err, git.ErrPublishVerificationFailed)

	if uncertain {
		writeDiagnostic(cmd.stderr, "Initialization unconfirmed. Inspect the remote branch before retrying:",
			printable(cmd.snapshot.Branch), cmd.snapshot.Commit)
	}

	if code, handled := reportContextError(err, cmd.stderr); handled {
		return code
	}

	switch {
	case errors.Is(err, git.ErrRemoteNotEmpty):
		writeDiagnostic(cmd.stderr, "Initialization requires an empty remote repository.")
	case !uncertain:
		writeDiagnostic(cmd.stderr, "Initialization failed. Check the source and destination.")
	}

	return exitFailure
}

// renderInitializedBranch reports success only after remote verification.
// Preserve the verified commit on stderr if the output stream fails.
func (cmd *packageCommand) renderInitializedBranch() int {
	result := cmd.result
	result.Status = "initialized"
	result.Pushed = true
	result.Target = cmd.snapshot.Commit

	var err error

	if cmd.options.json {
		err = cmd.ui.renderJSON(cmd.stdout, result, cmd.options)
	} else {
		_, err = fmt.Fprintf(cmd.stdout, "Initialized %s on %s. Verified commit %s.\n",
			printable(result.Package), printable(result.Branch), result.Target)
	}

	if err != nil {
		writeDiagnostic(cmd.stderr, "Unable to write result. Verified branch:", printable(result.Branch), result.Target)
		return exitFailure
	}

	return exitSuccess
}
