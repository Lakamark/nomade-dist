package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// display describes the presentation capabilities of the terminal.
type display struct {
	rich  bool
	color bool
}

// report contains the result of a package operation.
//
// The JSON field names form part of the CLI output contract.
type report struct {
	Package string `json:"package"`
	Source  string `json:"source"`
	Remote  string `json:"remote,omitempty"`
	Branch  string `json:"branch"`
	Status  string `json:"status"`

	Local  string `json:"local_commit"`
	Target string `json:"remote_commit"`
	Cached bool   `json:"cache_hit"`

	Ahead  int `json:"ahead"`
	Behind int `json:"behind"`

	DryRun bool   `json:"dry_run,omitempty"`
	Pushed bool   `json:"published,omitempty"`
	Ref    string `json:"prepared_ref,omitempty"`
}

// detectDisplay determines the terminal capabilities of the
// standard output and diagnostic streams independently.
//
// Non-file writers, redirected files and pipes are treated
// as non-interactive output destinations.
func detectDisplay(
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) display {
	var outputTerminal bool
	var diagnosticTerminal bool
	var ansi bool

	if out, ok := stdout.(*os.File); ok {
		outputTerminal, ansi = terminal(out)
	}

	if diag, ok := stderr.(*os.File); ok {
		diagnosticTerminal, _ = terminal(diag)
	}

	return resolveDisplay(
		opts,
		outputTerminal,
		diagnosticTerminal,
		ansi,
	)
}

// resolveDisplay determines presentation capabilities from
// command options, terminal characteristics and environment
// variables.
//
// Rich presentation requires both streams to be interactive.
// Pretty JSON highlighting requires only an ANSI-capable
// standard output terminal.
//
// JSON output never enables rich progress indicators.
func resolveDisplay(
	opts options,
	outputTerminal bool,
	diagnosticTerminal bool,
	ansi bool,
) display {
	if opts.plain {
		return display{}
	}

	if os.Getenv("TERM") == "dumb" || os.Getenv("CI") != "" {
		return display{}
	}

	color := outputTerminal &&
		ansi &&
		!opts.noColor &&
		os.Getenv("NO_COLOR") == ""

	if opts.json {
		return display{
			color: opts.pretty && color,
		}
	}

	rich := outputTerminal && diagnosticTerminal

	return display{
		rich:  rich,
		color: rich && color,
	}
}

// remoteLabel returns the host and escaped path of a supported
// remote URL.
//
// Credentials, query parameters and fragments are omitted.
// Local paths and scp-like remotes are hidden because they may
// contain sensitive information.
func remoteLabel(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}

	switch u.Scheme {
	case "https", "ssh":
		return u.Host + u.EscapedPath()

	default:
		return ""
	}
}

// printable replaces non-printable characters before displaying
// values in terminal output.
func printable(value string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '?'
		}

		return r
	}, value)
}

// paint applies an ANSI color when terminal colors are enabled.
func (d display) paint(text, color string) string {
	if !d.color {
		return text
	}

	return "\033[" + color + "m" + text + "\033[0m"
}

// label renders the standard distribution status using
// the shared terminal presentation component.
func (d display) label(status distribution.Status) string {
	return terminalui.RenderStatusLabel(status, false, d.color)
}

// resultLabel selects the label for a completed package operation.
//
// Publication, simulation and preparation take precedence
// over the underlying distribution status.
func (d display) resultLabel(
	result report,
	status distribution.Status,
) string {
	switch {
	case result.Pushed:
		return d.paint(
			"✓ published and verified",
			"32",
		)

	case result.DryRun:
		return d.paint(
			"✓ dry run: ready to publish (no push)",
			"36",
		)

	case result.Ref != "":
		return d.paint("✓ prepared", "32")

	default:
		return d.label(status)
	}
}

// render selects the output format for a package report.
//
// JSON output takes precedence over terminal presentation.
// Write errors are propagated to the caller.
func (d display) render(
	w io.Writer,
	opts options,
	result report,
	status distribution.Status,
	elapsed time.Duration,
) error {
	result.Status = status.String()

	if result.Pushed {
		result.Status = "published"
	}

	switch {
	case opts.json:
		return d.renderJSON(w, result, opts)

	case d.rich:
		if !opts.prepare && !opts.publish && !opts.review {
			return d.renderRichStatus(w, result, status, elapsed)
		}

		return d.renderRich(w, result, status, elapsed)

	default:
		return renderPlain(w, result)
	}
}

// renderPlain writes a compact, human-readable package report.
//
// Dry-run output takes precedence over preparation references
// because simulated publications also expose a prepared reference.
func renderPlain(w io.Writer, result report) error {
	switch {
	case result.DryRun:
		_, err := fmt.Fprintf(
			w,
			"%s: dry run: would publish %.7s to %s (no push)\n",
			result.Package,
			result.Local,
			printable(result.Branch),
		)

		return err

	case result.Ref != "":
		_, err := fmt.Fprintf(
			w,
			"%s: prepared %s\n",
			result.Package,
			result.Ref,
		)

		return err

	default:
		_, err := fmt.Fprintf(
			w,
			"%s: %s\n",
			result.Package,
			result.Status,
		)

		return err
	}
}

// renderRich builds a detailed terminal report.
//
// The report is assembled in memory and written to the output
// stream in a single operation.
func (d display) renderRich(
	w io.Writer,
	result report,
	status distribution.Status,
	elapsed time.Duration,
) error {
	var buf strings.Builder

	label := d.resultLabel(result, status)

	// Package summary.
	fmt.Fprintf(
		&buf,
		"\n  %s  %s\n\n",
		result.Package,
		label,
	)

	// Local preparation.
	if result.Ref != "" {
		fmt.Fprintf(&buf, "  Ref       %s\n", result.Ref)
	}

	// Package configuration.
	fmt.Fprintf(
		&buf,
		"  Source    %s\n",
		printable(result.Source),
	)

	if result.Remote != "" {
		fmt.Fprintf(
			&buf,
			"  Repo      %s\n",
			printable(result.Remote),
		)
	}

	fmt.Fprintf(
		&buf,
		"  Branch    %s\n",
		printable(result.Branch),
	)

	// Revision comparison.
	fmt.Fprintf(
		&buf,
		"  Local     %.7s    ahead %d\n",
		result.Local,
		result.Ahead,
	)

	fmt.Fprintf(
		&buf,
		"  Remote    %.7s    behind %d\n",
		result.Target,
		result.Behind,
	)

	// Execution duration.
	fmt.Fprintf(
		&buf,
		"\n  Completed in %.2fs\n",
		elapsed.Seconds(),
	)

	_, err := io.WriteString(w, buf.String())

	return err
}

// startStep displays progress while a command operation is running.
//
// The diagnostic stream belongs to the progress animation until
// the returned completion callback finishes.
//
// The caller must invoke the callback exactly once.
// Plain and JSON output use a no-op callback.
func (d display) startStep(
	ctx context.Context,
	w io.Writer,
	title string,
) func(string, error) {
	if !d.rich {
		return func(string, error) {}
	}

	stop := make(chan struct{})
	done := make(chan struct{})

	writeDiagnosticf(
		w,
		"  %s %s",
		d.paint("·", "36"),
		title,
	)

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

				writeDiagnosticf(
					w,
					"\r  %s %s",
					d.paint(frame, "36"),
					title,
				)
			}
		}
	}()

	return func(completed string, err error) {
		close(stop)

		// Wait for the animation to release the diagnostic stream.
		<-done

		// Clear the progress line when no completion message is requested.
		if err == nil && completed == "" {
			writeDiagnosticf(w, "\r%*s\r", len(title)+4, "")
			return
		}

		icon := d.paint("✓", "32")

		if err != nil {
			icon = d.paint("✗", "31")
			completed = title
		}

		writeDiagnosticf(
			w,
			"\r  %s %-*s\n",
			icon,
			len(title),
			completed,
		)
	}
}

// writeJSON writes one newline-terminated JSON value.
// Pretty output uses two spaces per indentation level.
func writeJSON(w io.Writer, value any, pretty bool) error {
	encoder := json.NewEncoder(w)
	if pretty {
		encoder.SetIndent("", "  ")
	}

	return encoder.Encode(value)
}

// renderJSON writes a JSON value using the selected output
// format and the terminal's available color capabilities.
//
// Compact JSON and uncolored output are written directly to
// the destination without an intermediate rendering buffer.
//
// Syntax highlighting is applied only to pretty JSON when
// terminal colors are enabled.
func (d display) renderJSON(
	w io.Writer,
	value any,
	opts options,
) error {
	if !opts.pretty || !d.color {
		return writeJSON(w, value, opts.pretty)
	}

	var buffer bytes.Buffer

	if err := writeJSON(&buffer, value, true); err != nil {
		return err
	}

	highlighted := terminalui.ColorizeJSON(buffer.Bytes())

	_, err := io.WriteString(w, highlighted)

	return err
}
