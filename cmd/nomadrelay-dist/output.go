package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

type options struct {
	plain, verbose, json, noColor, prepare, dryRun, publish, yes, all bool
}

func parsePackageOptions(args []string) (string, options, bool) {
	return parseOptions(args, true)
}

func parseOptions(args []string, needsName bool) (string, options, bool) {
	var opts options
	var name string
	for _, arg := range args {
		switch arg {
		case "--dry-run":
			if opts.dryRun {
				return "", opts, false
			}
			opts.dryRun = true
		case "--plain":
			opts.plain = true
		case "--no-color":
			opts.noColor = true
		case "--verbose":
			opts.verbose = true
		case "--json":
			opts.json = true
		default:
			if name != "" || arg == "" || strings.HasPrefix(arg, "-") {
				return "", opts, false
			}
			name = arg
		}
	}

	return name, opts, (name != "") == needsName && !(opts.json && opts.plain)
}

type display struct {
	rich, color bool
}

func detectDisplay(stdout, stderr io.Writer, opts options) display {
	out, ok := stdout.(*os.File)
	diag, okErr := stderr.(*os.File)
	if !ok || !okErr || opts.plain || opts.json || os.Getenv("TERM") == "dumb" || os.Getenv("CI") != "" {
		return display{}
	}

	a, ansi := terminal(out)
	b, _ := terminal(diag)
	rich := a && b

	return display{rich, rich && ansi && !opts.noColor && os.Getenv("NO_COLOR") == ""}
}

// Only display the host and path of recognized URLs. Local and scp-like
// remotes can include sensitive information, so omit them.
func remoteLabel(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "ssh") {
		return ""
	}

	return u.Host + u.EscapedPath()
}

func printable(value string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '?'
		}
		return r
	}, value)
}

type report struct {
	Package string `json:"package"`
	Source  string `json:"source"`
	Remote  string `json:"remote,omitempty"`
	Branch  string `json:"branch"`
	Status  string `json:"status"`
	Local   string `json:"local_commit"`
	Target  string `json:"remote_commit"`
	Cached  bool   `json:"cache_hit"`
	Ahead   int    `json:"ahead"`
	Behind  int    `json:"behind"`
	DryRun  bool   `json:"dry_run,omitempty"`
	Pushed  bool   `json:"published,omitempty"`
	Ref     string `json:"prepared_ref,omitempty"`
}

func (d display) paint(text, color string) string {
	if d.color {
		return "\033[" + color + "m" + text + "\033[0m"
	}

	return text
}

func (d display) label(status distribution.Status) string {
	symbol, color := "?", "37"
	switch status {
	case distribution.UpToDate:
		symbol, color = "✓", "32"
	case distribution.UpdateAvailable:
		symbol, color = "↑", "94"
	case distribution.DistributionAhead:
		symbol, color = "↓", "33"
	case distribution.Diverged:
		symbol, color = "↔", "38;5;208"
	case distribution.Unrelated:
		symbol, color = "!", "31"
	}

	return d.paint(symbol+" "+status.String(), color)
}

func (d display) render(w io.Writer, opts options, result report, status distribution.Status, elapsed time.Duration) error {
	result.Status = status.String()
	if result.Pushed {
		result.Status = "published"
	}
	if opts.json {
		return json.NewEncoder(w).Encode(result)
	}
	if !d.rich {
		if result.DryRun {
			_, err := fmt.Fprintf(w, "%s: dry run: would publish %.7s to %s (no push)\n", result.Package, result.Local, printable(result.Branch))
			return err
		}
		if result.Ref != "" {
			_, err := fmt.Fprintf(w, "%s: prepared %s\n", result.Package, result.Ref)
			return err
		}
		_, err := fmt.Fprintf(w, "%s: %s\n", result.Package, result.Status)
		return err
	}

	var buf strings.Builder
	label := d.label(status)
	if result.Pushed {
		label = d.paint("✓ published and verified", "32")
	} else if result.DryRun {
		label = d.paint("✓ dry run: ready to publish (no push)", "36")
	} else if result.Ref != "" {
		label = d.paint("✓ prepared", "32")
	}
	fmt.Fprintf(&buf, "\n  %s  %s\n\n", result.Package, label)
	if result.Ref != "" {
		fmt.Fprintf(&buf, "  Ref       %s\n", result.Ref)
	}
	fmt.Fprintf(&buf, "  Source    %s\n", printable(result.Source))
	if result.Remote != "" {
		fmt.Fprintf(&buf, "  Repo      %s\n", printable(result.Remote))
	}
	fmt.Fprintf(&buf, "  Branch    %s\n", printable(result.Branch))
	fmt.Fprintf(&buf, "  Local     %.7s    ahead %d\n", result.Local, result.Ahead)
	fmt.Fprintf(&buf, "  Remote    %.7s    behind %d\n", result.Target, result.Behind)
	fmt.Fprintf(&buf, "\n  Completed in %.2fs\n", elapsed.Seconds())
	_, err := io.WriteString(w, buf.String())

	return err
}

// startStep owns the diagnostic stream until its completion callback returns.
func (d display) startStep(ctx context.Context, w io.Writer, title string) func(string, error) {
	if !d.rich {
		return func(string, error) {}
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	fmt.Fprintf(w, "  %s %s", d.paint("·", "36"), title)
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		for i := 0; ; i++ {
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-ticker.C:
				frame := string(frames[i%len(frames)])
				fmt.Fprintf(w, "\r  %s %s", d.paint(frame, "36"), title)
			}
		}
	}()

	return func(completed string, err error) {
		close(stop)
		<-done
		icon := d.paint("✓", "32")
		if err != nil {
			icon, completed = d.paint("✗", "31"), title
		}
		fmt.Fprintf(w, "\r  %s %-*s\n", icon, len(title), completed)
	}
}
