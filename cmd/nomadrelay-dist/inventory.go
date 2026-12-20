package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

type item struct {
	Package string `json:"package"`
	Source  string `json:"source"`
	Branch  string `json:"branch"`
	State   string `json:"preparation,omitempty"`
	Status  string `json:"status,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (ui display) inventory(ctx context.Context, dir string, out, diag io.Writer, opts options) int {
	start := time.Now()
	if code, ok := reportContextError(ctx.Err(), diag); ok {
		return code
	}
	cfg, err := config.Load(filepath.Join(dir, configurationFile))
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitFailure
	}

	names := cfg.Names()
	rows := make([]item, len(names))
	packages := make([]distribution.Package, len(names))
	for i, name := range names {
		pkg, err := cfg.Package(name)
		if err != nil {
			fmt.Fprintln(diag, err)
			return exitFailure
		}
		packages[i] = pkg
		rows[i] = item{Package: name, Source: pkg.Prefix(), Branch: pkg.Branch()}
	}
	repo := git.NewRepository(dir)
	title := "Reading preparations"
	if opts.all {
		title = fmt.Sprintf("Inspecting %d packages", len(names))
	}
	finish := ui.startStep(ctx, diag, title)
	if opts.all {
		err = inspectAll(ctx, repo, packages, rows)
	} else {
		err = listPreparations(ctx, repo, rows)
	}
	finish("Inventory complete", err)
	if err != nil {
		if code, ok := reportContextError(err, diag); ok {
			return code
		}
		fmt.Fprintln(diag, err)
		return exitFailure
	}

	code := exitSuccess
	var buf strings.Builder
	table := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	if !opts.all {
		fmt.Fprintln(table, "Package\tSource\tBranch\tPrepared")
	}
	for _, row := range rows {
		if row.Error != "" {
			code = exitFailure
			fmt.Fprintf(diag, "%s: %s\n", row.Package, row.Error)
		}
		if opts.all {
			fmt.Fprintf(table, "%s: %s\n", row.Package, row.Status)
		} else {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", row.Package, printable(row.Source), printable(row.Branch), row.State)
		}
	}
	table.Flush()
	if opts.json {
		err = json.NewEncoder(out).Encode(rows)
	} else {
		_, err = io.WriteString(out, buf.String())
	}
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitFailure
	}
	if opts.verbose || ui.rich {
		fmt.Fprintf(diag, "%d packages in %.2fs\n", len(rows), time.Since(start).Seconds())
	}
	return code
}

func listPreparations(ctx context.Context, repo *git.Repository, rows []item) error {
	out, err := repo.Run(ctx, "for-each-ref", "--format=%(refname)", "refs/nomadrelay/prepared/", "refs/nomadrelay/preparation-meta/")
	if err != nil {
		return err
	}
	refs := make(map[string]bool)
	for _, ref := range strings.Fields(out) {
		refs[ref] = true
	}
	for i, row := range rows {
		commit := refs["refs/nomadrelay/prepared/"+row.Package]
		meta := refs["refs/nomadrelay/preparation-meta/"+row.Package]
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

// inspectAll takes one source snapshot. Each worker owns a distinct row,
// so concurrent inspections cannot interleave terminal writes.
func inspectAll(ctx context.Context, repo *git.Repository, packages []distribution.Package, rows []item) error {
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
				id, err := repo.SplitSubtreeCached(ctx, head, pkg.Prefix())
				if err == nil {
					var status distribution.Status
					status, err = inspector.InspectRemote(ctx, id, pkg.Remote(), pkg.Branch())
					rows[i].Status = status.String()
				}
				if err != nil {
					rows[i].Status = "failed"
					rows[i].Error = printable(err.Error())
				}
			}
		}()
	}
	wg.Wait()
	return ctx.Err()
}
