package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

type check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// doctor only reads local state. It does not create test refs or fetch.
func (ui display) doctor(ctx context.Context, dir string, out, diag io.Writer, opts options) int {
	repo := git.NewRepository(dir)
	var checks []check
	code := exitSuccess
	add := func(name, detail string, err error) {
		if err != nil {
			code = exitFailure
			detail = err.Error()
		}
		checks = append(checks, check{name, err == nil, printable(detail)})
	}

	version, err := repo.Run(ctx, "--version")
	add("Git", version, err)
	err = repo.CheckSubtree(ctx)
	add("Subtree", "available", err)
	head, err := repo.Head(ctx)
	add("Repository HEAD", head, err)
	shallow, err := repo.IsShallow(ctx)
	if err == nil && shallow {
		err = fmt.Errorf("shallow repository")
	}
	add("History", "complete", err)
	cfg, err := config.Load(filepath.Join(dir, configurationFile))
	detail := ""
	if err == nil {
		detail = fmt.Sprintf("%d packages", len(cfg.Names()))
	}
	add("Configuration", detail, err)
	_, err = repo.Run(ctx, "for-each-ref", "--count=1", "refs/nomadrelay/cache/")
	add("Cache references", "readable", err)
	if result, handled := reportContextError(ctx.Err(), diag); handled {
		return result
	}

	if opts.json {
		err = json.NewEncoder(out).Encode(checks)
	} else {
		for _, c := range checks {
			label := "OK"
			if !c.OK {
				label = "FAIL"
			}
			if ui.rich {
				if c.OK {
					label = ui.paint("✓", "32")
				} else {
					label = ui.paint("✗", "31")
				}
			}
			_, err = fmt.Fprintf(out, "%s %s: %s\n", label, c.Name, c.Detail)
			if err != nil {
				break
			}
		}
	}
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitFailure
	}
	return code
}
