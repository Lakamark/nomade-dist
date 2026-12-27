package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// reviewReport contains the result of a package review operation.
//
// Dry-run reports describe the planned review branch without
// publishing it. Completed reviews include the verified commit.
//
// JSON field names form part of the CLI output contract.
type reviewReport struct {
	Package string `json:"package"`
	Base    string `json:"base_branch"`
	Remote  string `json:"remote_commit"`
	Local   string `json:"local_commit"`
	Branch  string `json:"review_branch"`
	Merge   bool   `json:"needs_merge"`
	DryRun  bool   `json:"dry_run"`
	Tip     string `json:"review_commit,omitempty"`
}

// reviewPackage plans and optionally publishes a package review
// branch without modifying the configured distribution branch.
//
// Publication requires explicit confirmation unless automatic
// consent was requested. The source is checked again before
// publishing to prevent stale preparation data from being used.
func (cmd *packageCommand) reviewPackage(ctx context.Context) int {
	p := cmd.snapshot

	plan, err := cmd.repository.PlanReview(
		ctx,
		p,
		cmd.result.Target,
	)
	if err != nil {
		return cmd.reviewFailure(err, "", "")
	}

	result := reviewReport{
		Package: p.Name,
		Base:    p.Branch,
		Remote:  cmd.result.Target,
		Local:   p.Commit,
		Branch:  plan.Branch(),
		Merge:   plan.NeedsMerge(),
		DryRun:  cmd.options.dryRun,
	}

	if !result.DryRun {
		if !cmd.options.yes {
			label := remoteLabel(p.Remote)

			if label == "" {
				label = "configured repository (see nomade-dist.json)"
			}

			_, err = fmt.Fprintf(
				cmd.stderr,
				"Create %s on %s for review into %s?\n"+
					"Base %s, source %s, merge %t\n"+
					"Type yes to continue: ",
				result.Branch,
				printable(label),
				printable(p.Branch),
				result.Remote,
				p.Commit,
				result.Merge,
			)
			if err != nil {
				return exitFailure
			}

			if err := readPublicationConsent(ctx, os.Stdin); err != nil {
				if code, handled := reportContextError(
					err,
					cmd.stderr,
				); handled {
					return code
				}

				writeDiagnostic(cmd.stderr, "review canceled")

				return exitFailure
			}
		}

		if err := recheckSource(
			ctx,
			cmd.repository,
			cmd.configPath,
			p,
		); err != nil {
			return cmd.reviewFailure(err, result.Branch, "")
		}

		result.Tip, err = cmd.repository.PushReview(ctx, plan)
		if err != nil {
			return cmd.reviewFailure(
				err,
				result.Branch,
				result.Tip,
			)
		}
	}

	if err := cmd.writeReviewResult(result); err != nil {
		writeDiagnostic(cmd.stderr, "unable to write review result")

		if result.Tip != "" {
			writeDiagnostic(
				cmd.stderr,
				"Verified review branch",
				result.Branch,
				result.Tip,
			)
		}

		return exitFailure
	}

	return exitSuccess
}

// writeReviewResult renders a completed review operation
// or dry-run plan using the selected output format.
//
// JSON output delegates formatting and syntax highlighting
// to the shared JSON renderer.
//
// Rendering is isolated from repository operations and does
// not create branches, modify references or publish commits.
func (cmd *packageCommand) writeReviewResult(
	result reviewReport,
) error {
	if cmd.options.json {
		return cmd.ui.renderJSON(
			cmd.stdout,
			result,
			cmd.options,
		)
	}

	if result.DryRun {
		_, err := fmt.Fprintf(
			cmd.stdout,
			"Dry run (no push): %s -> %s\n"+
				"Base %s, source %s, merge %t\n",
			result.Branch,
			printable(result.Base),
			result.Remote,
			result.Local,
			result.Merge,
		)

		return err
	}

	_, err := fmt.Fprintf(
		cmd.stdout,
		"Verified %s at %s. "+
			"Open a pull request into %s and use a merge commit.\n",
		result.Branch,
		result.Tip,
		printable(result.Base),
	)

	return err
}

// reviewFailure translates review workflow errors into
// actionable diagnostics without exposing raw Git errors.
//
// When a review commit may already have been published,
// the branch and commit are reported to help the user
// inspect the remote state before retrying.
func (cmd *packageCommand) reviewFailure(
	err error,
	branch string,
	tip string,
) int {
	if tip != "" {
		writeDiagnostic(
			cmd.stderr,
			"Inspect the review branch and base before retrying:",
			branch,
			tip,
		)
	}

	if code, handled := reportContextError(err, cmd.stderr); handled {
		return code
	}

	switch {
	case errors.Is(err, git.ErrReviewConflict):
		writeDiagnostic(
			cmd.stderr,
			"Review blocked: remote content changed since the common ancestor.",
		)

	case errors.Is(err, git.ErrReviewHistory):
		writeDiagnostic(
			cmd.stderr,
			"Review requires new package content and one unambiguous common ancestor.",
		)

	case errors.Is(err, git.ErrReviewExists):
		writeDiagnostic(
			cmd.stderr,
			"Review branch already exists. Inspect it before continuing.",
		)

	case errors.Is(err, git.ErrReviewStale):
		writeDiagnostic(
			cmd.stderr,
			"Distribution branch changed. Run status again.",
		)

	case errors.Is(err, git.ErrPublishUncertain):
		writeDiagnostic(
			cmd.stderr,
			"Review push failed or was interrupted.",
		)

	case errors.Is(err, git.ErrPublishVerificationFailed):
		writeDiagnostic(
			cmd.stderr,
			"Could not verify the review push.",
		)

	default:
		writeDiagnostic(
			cmd.stderr,
			"Review failed. Check the source, destination and Git identity.",
		)
	}

	return exitFailure
}
