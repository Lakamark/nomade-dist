package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

type item struct {
	Package string `json:"package"`
	Source  string `json:"source"`
	Branch  string `json:"branch"`
	State   string `json:"preparation,omitempty"`
	Status  string `json:"status,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (ui display) inventory(
	ctx context.Context,
	dir string,
	out, diag io.Writer,
	opts options,
) int {
	start := time.Now()
	if code, handled := reportContextError(ctx.Err(), diag); handled {
		return code
	}

	cfg, err := config.Load(filepath.Join(dir, configurationFile))
	if err != nil {
		writeDiagnosticf(diag, "unable to load %s\n", configurationFile)
		return exitFailure
	}

	names := cfg.Names()
	rows := make([]item, len(names))
	packages := make([]distribution.Package, len(names))

	for i, name := range names {
		pkg, packageErr := cfg.Package(name)
		if packageErr != nil {
			writeDiagnosticf(diag, "unable to resolve package %q\n", name)
			return exitFailure
		}

		packages[i] = pkg
		rows[i] = item{
			Package: name,
			Source:  pkg.Prefix(),
			Branch:  pkg.Branch(),
		}
	}

	repo := git.NewRepository(dir)
	title := "Reading preparations"
	if opts.all {
		title = "Inspecting " + packageCount(len(rows))
	}

	finish := ui.startStep(ctx, diag, title)
	if opts.all {
		err = inspectAll(ctx, repo, packages, rows)
	} else {
		err = listPreparations(ctx, repo, rows)
	}

	// Keep successful inspection progress transient unless
	// detailed diagnostics were explicitly requested.
	if opts.all && opts.verbose {
		finish("Inventory complete", err)
	} else {
		finish("", err)
	}

	if err != nil {
		if code, handled := reportContextError(err, diag); handled {
			return code
		}

		writeDiagnosticf(diag, "read inventory: %s\n", inspectionDiagnostic(err))
		return exitFailure
	}

	// Interactive status tables already include inspection
	// diagnostics in the details column.
	//
	// Preserve separate diagnostics for machine-readable output,
	// plain text and explicitly requested verbose output.
	tableIncludesDiagnostics := ui.rich &&
		opts.all &&
		!opts.json &&
		!opts.plain &&
		!opts.verbose

	// Count inspection failures while preserving successful rows
	// and the diagnostics required by the selected output format.
	failed := 0

	for _, row := range rows {
		if row.Error == "" {
			continue
		}

		failed++

		if !tableIncludesDiagnostics {
			writeDiagnosticf(
				diag,
				"%s: %s\n",
				row.Package,
				row.Error,
			)
		}
	}

	if err := ui.writeInventory(out, opts, rows); err != nil {
		writeDiagnostic(diag, "unable to write inventory")

		return exitFailure
	}

	elapsed := time.Since(start)

	if ui.rich && !opts.json {
		var summary string

		if opts.all {
			summary = terminalui.RenderDistributionStatusSummary(
				len(rows),
				failed,
				elapsed,
				ui.color,
			)
		} else {
			summary = terminalui.RenderInventorySummary(
				packageCount(len(rows)),
				elapsed,
				ui.color,
			)
		}

		writeDiagnosticf(diag, "\n  %s\n", summary)
	} else if opts.verbose {
		writeDiagnosticf(
			diag,
			"%s in %.2fs\n",
			packageCount(len(rows)),
			elapsed.Seconds(),
		)
	}

	if failed > 0 {
		return exitFailure
	}

	return exitSuccess
}

// writeInventory renders the package inventory according to
// the requested output format and terminal capabilities.
func (ui display) writeInventory(
	out io.Writer,
	opts options,
	rows []item,
) error {
	if opts.json {
		return ui.renderJSON(out, rows, opts)
	}

	if ui.rich {
		if opts.all {
			return ui.renderRichDistributionStatus(out, rows)
		}

		return ui.renderRichInventory(out, rows)
	}

	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	if !opts.all {
		if _, err := fmt.Fprintln(
			table,
			"Package\tSource\tBranch\tPrepared",
		); err != nil {
			return err
		}
	}

	for _, row := range rows {
		var err error

		if opts.all {
			_, err = fmt.Fprintf(
				table,
				"%s: %s\n",
				row.Package,
				row.Status,
			)
		} else {
			_, err = fmt.Fprintf(
				table,
				"%s\t%s\t%s\t%s\n",
				row.Package,
				printable(row.Source),
				printable(row.Branch),
				row.State,
			)
		}

		if err != nil {
			return err
		}
	}

	return table.Flush()
}

func listPreparations(ctx context.Context, repo *git.Repository, rows []item) error {
	const prepared = git.PreparedNamespace
	const metadata = git.PreparationMetadataNamespace

	out, err := repo.Run(ctx, "for-each-ref", "--format=%(refname)", prepared, metadata)
	if err != nil {
		return err
	}

	refs := make(map[string]bool)
	for _, ref := range strings.Fields(out) {
		refs[ref] = true
	}

	for i, row := range rows {
		commit := refs[prepared+row.Package]
		meta := refs[metadata+row.Package]

		switch {
		case commit && meta:
			rows[i].State = "yes"
		case commit || meta:
			rows[i].State = "incomplete"
		default:
			rows[i].State = "no"
		}
	}

	return nil
}

// Workers share one source revision and each row has exactly one writer.
func inspectAll(
	ctx context.Context,
	repo *git.Repository,
	packages []distribution.Package,
	rows []item,
) error {
	head, err := repo.Head(ctx)
	if err != nil {
		return err
	}

	jobs := make(chan int, len(rows))
	for i := range rows {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for range min(4, len(rows)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inspector := distribution.NewInspector(repo)

			for i := range jobs {
				if ctx.Err() != nil {
					return
				}

				pkg := packages[i]
				id, extractErr := repo.SplitSubtreeCached(ctx, head, pkg.Prefix())
				if extractErr != nil {
					rows[i].failInspection(extractErr)
					continue
				}

				status, inspectErr := inspector.InspectRemote(ctx, id, pkg.Remote(), pkg.Branch())
				if inspectErr != nil {
					rows[i].failInspection(inspectErr)
					continue
				}

				rows[i].Status = status.String()
			}
		}()
	}

	wg.Wait()
	return ctx.Err()
}

// Only store a public diagnostic. Both JSON and stderr use this field.
func (row *item) failInspection(err error) {
	row.Status = "failed"
	row.Error = inspectionDiagnostic(err)
}
