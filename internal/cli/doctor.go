package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// check represents the public result of a local diagnostic.
type check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// doctor inspects local state without fetching remote objects
// or creating temporary references.
func (ui display) doctor(
	ctx context.Context,
	dir string,
	out io.Writer,
	diag io.Writer,
	opts options,
) int {
	if code, handled := reportContextError(ctx.Err(), diag); handled {
		return code
	}

	repository := git.NewRepository(dir)

	checks := runDoctorChecks(ctx, repository, dir)

	if code, handled := reportContextError(ctx.Err(), diag); handled {
		return code
	}

	if err := ui.writeDoctorResults(out, checks, opts); err != nil {
		writeDiagnostic(diag, "unable to write diagnostic results")

		return exitFailure
	}

	for _, result := range checks {
		if !result.OK {
			return exitFailure
		}
	}

	return exitSuccess
}

// runDoctorChecks collects local diagnostics without exposing
// raw Git errors or configuration paths.
func runDoctorChecks(
	ctx context.Context,
	repository *git.Repository,
	dir string,
) []check {
	checks := make([]check, 0, 6)

	version, err := repository.Run(ctx, "--version")

	checks = append(checks, newDoctorCheck(
		"Git",
		version,
		"Git is unavailable",
		err,
	))

	err = repository.CheckSubtree(ctx)

	checks = append(checks, newDoctorCheck(
		"Subtree",
		"available",
		"Git subtree is unavailable",
		err,
	))

	head, err := repository.Head(ctx)

	checks = append(checks, newDoctorCheck(
		"Repository HEAD",
		head,
		"unable to resolve repository HEAD",
		err,
	))

	checks = append(
		checks,
		checkRepositoryHistory(ctx, repository),
	)

	checks = append(
		checks,
		checkConfiguration(dir),
	)

	_, err = repository.Run(
		ctx,
		"for-each-ref",
		"--count=1",
		"refs/nomadrelay/cache/",
	)

	checks = append(checks, newDoctorCheck(
		"Cache references",
		"readable",
		"unable to read cache references",
		err,
	))

	return checks
}

// newDoctorCheck selects a predefined public diagnostic
// when an operation fails.
func newDoctorCheck(
	name string,
	success string,
	failure string,
	err error,
) check {
	if err != nil {
		return check{
			Name:   name,
			OK:     false,
			Detail: failure,
		}
	}

	return check{
		Name:   name,
		OK:     true,
		Detail: printable(success),
	}
}

// checkRepositoryHistory verifies that the repository
// contains complete commit history.
func checkRepositoryHistory(
	ctx context.Context,
	repository *git.Repository,
) check {
	shallow, err := repository.IsShallow(ctx)

	if err != nil {
		return check{
			Name:   "History",
			OK:     false,
			Detail: "unable to inspect repository history",
		}
	}

	if shallow {
		return check{
			Name:   "History",
			OK:     false,
			Detail: "shallow repository",
		}
	}

	return check{
		Name:   "History",
		OK:     true,
		Detail: "complete",
	}
}

// checkConfiguration validates the configuration without
// exposing its contents or absolute filesystem path.
func checkConfiguration(dir string) check {
	path := filepath.Join(dir, configurationFile)

	cfg, err := config.Load(path)
	if err != nil {
		return check{
			Name:   "Configuration",
			OK:     false,
			Detail: "unable to load " + configurationFile,
		}
	}

	return check{
		Name:   "Configuration",
		OK:     true,
		Detail: fmt.Sprintf("%d packages", len(cfg.Names())),
	}
}

// writeDoctorResults renders local diagnostics as JSON
// or human-readable output.
func (ui display) writeDoctorResults(
	out io.Writer,
	checks []check,
	opts options,
) error {
	if opts.json {
		return json.NewEncoder(out).Encode(checks)
	}

	for _, result := range checks {
		label := ui.doctorLabel(result.OK)

		_, err := fmt.Fprintf(
			out,
			"%s %s: %s\n",
			label,
			result.Name,
			result.Detail,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// doctorLabel returns the appropriate terminal status label.
func (ui display) doctorLabel(ok bool) string {
	if ui.rich {
		if ok {
			return ui.paint("✓", "32")
		}

		return ui.paint("✗", "31")
	}

	if ok {
		return "OK"
	}

	return "FAIL"
}
