package cli

import (
	"time"
)

// renderPackage writes the final package report and optional
// execution diagnostics.
func (cmd *packageCommand) renderPackage() int {
	if cmd.options.verbose {
		cmd.renderVerbose()
	}

	err := cmd.ui.render(
		cmd.stdout,
		cmd.options,
		cmd.result,
		cmd.status,
		time.Since(cmd.startedAt),
	)

	if err != nil {
		return cmd.reportRenderFailure(err)
	}

	return exitSuccess
}

// renderVerbose writes additional package comparison details.
func (cmd *packageCommand) renderVerbose() {
	writeDiagnosticf(
		cmd.stderr,
		"local=%s remote=%s cache_hit=%t ahead=%d behind=%d\n",
		cmd.result.Local,
		cmd.result.Target,
		cmd.result.Cached,
		cmd.result.Ahead,
		cmd.result.Behind,
	)
}

// reportRenderFailure distinguishes output failures occurring
// before and after a verified publication.
func (cmd *packageCommand) reportRenderFailure(err error) int {
	if cmd.result.Pushed {
		writeDiagnosticf(
			cmd.stderr,
			"published and verified, but output failed: %v\n",
			err,
		)
	} else {
		writeDiagnosticf(cmd.stderr, "write status: %v\n", err)
	}

	return exitFailure
}
