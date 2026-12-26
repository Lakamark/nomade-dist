package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// failingOutputWriter simulates an output stream that
// consistently fails to write data.
type failingOutputWriter struct {
	err error
}

// Write always returns the configured write error.
func (w failingOutputWriter) Write(_ []byte) (int, error) {
	return 0, w.err
}

// TestStatusRedirectedOutput verifies that redirected output
// remains plain and excludes interactive progress messages.
func TestStatusRedirectedOutput(t *testing.T) {
	t.Parallel()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer reader.Close()
	defer writer.Close()

	if detectDisplay(writer, writer, options{}).rich {
		t.Fatal("pipe must use plain output")
	}

	var out bytes.Buffer

	ui := display{}
	ctx := context.Background()

	finish := ui.startStep(ctx, &out, "Loading")
	finish("Done", nil)

	result := report{
		Package: "core",
	}

	err = ui.render(
		&out,
		options{},
		result,
		distribution.UpToDate,
		0,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := "core: up to date\n"

	if out.String() != want {
		t.Errorf("expected %q, got %q", want, out.String())
	}
}

// TestStatusPresentation verifies interactive status rendering
// with and without terminal colors.
func TestStatusPresentation(t *testing.T) {
	t.Parallel()

	statuses := []distribution.Status{
		distribution.UpToDate,
		distribution.UpdateAvailable,
		distribution.DistributionAhead,
		distribution.Diverged,
		distribution.Unrelated,
	}

	for _, status := range statuses {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			t.Run("without color", func(t *testing.T) {
				testStatusPresentation(t, status, false)
			})

			t.Run("with color", func(t *testing.T) {
				testStatusPresentation(t, status, true)
			})
		})
	}
}

// testStatusPresentation checks status formatting, abbreviated
// revisions and terminal control sequence handling.
func testStatusPresentation(
	t *testing.T,
	status distribution.Status,
	color bool,
) {
	t.Helper()

	result := report{
		Package: "core",
		Branch:  "main",
		Source:  "a\x1bb",
		Local:   "12345678",
		Ahead:   2,
	}

	output := renderStatusForTest(t, result, status, color)

	hasColor := strings.Contains(output, "\x1b[")

	if hasColor != color {
		t.Errorf("unexpected color mode: %q", output)
	}

	if strings.Contains(output, "a\x1b") {
		t.Errorf("unsafe control sequence: %q", output)
	}

	assertStatusContains(t, output,
		status.String(),
		"1234567 ",
		"↑ 2 ahead",
		"1.00s",
	)
}

// TestStatusRemoteLabel verifies that remote labels exclude
// credentials, query parameters and unsupported locations.
func TestStatusRemoteLabel(t *testing.T) {
	t.Parallel()

	raw := "https://user:secret@example.com/team/core.git?token=x#secret"
	want := "example.com/team/core.git"

	if got := remoteLabel(raw); got != want {
		t.Fatalf("expected remote label %q, got %q", want, got)
	}

	invalidRemotes := []string{
		"../local",
		"user@host:path",
		"https://%zz",
	}

	for _, remote := range invalidRemotes {
		if got := remoteLabel(remote); got != "" {
			t.Errorf("expected omitted remote for %q", remote)
		}
	}
}

// TestStatusProgressStops verifies that progress indicators
// stop after successful completion and cancellation.
func TestStatusProgressStops(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ui := display{rich: true}

	var progress bytes.Buffer

	finish := ui.startStep(ctx, &progress, "Extracting")
	finish("Extracted", nil)

	finish = ui.startStep(ctx, &progress, "Inspecting")

	cancel()
	finish("", ctx.Err())

	output := progress.String()

	if !strings.Contains(output, "✓ Extracted") {
		t.Errorf("missing completed progress message: %q", output)
	}

	if !strings.HasSuffix(output, "✗ Inspecting\n") {
		t.Errorf("unexpected cancellation message: %q", output)
	}
}

// TestStatusJSONReportsColdAndWarmCache verifies JSON reports
// before and after populating the subtree extraction cache.
func TestStatusJSONReportsColdAndWarmCache(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial package")

	target := f.extractPackage()

	f.createDistribution(target)
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()

	// Cache checks must remain sequential.
	assertStatusJSONCache(t, f.directory, target, false)
	assertStatusJSONCache(t, f.directory, target, true)

	assertVerbosePlainStatus(t, f.directory)
}

// assertStatusJSONCache verifies the JSON report and its
// expected cache state for a package update.
func assertStatusJSONCache(
	t *testing.T,
	directory string,
	target string,
	warm bool,
) {
	t.Helper()

	code, out, diag := runCLI(
		directory,
		"status",
		"--json",
		"core",
	)

	if code != exitSuccess {
		t.Fatalf("unexpected exit %d: %q", code, diag)
	}

	if diag != "" {
		t.Fatalf("unexpected JSON diagnostics: %q", diag)
	}

	var result report

	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("decode status report: %v", err)
	}

	if result.Status != "update available" {
		t.Errorf("unexpected status: %q", result.Status)
	}

	if result.Cached != warm {
		t.Errorf("expected cache state %t, got %t", warm, result.Cached)
	}

	if result.Target != target {
		t.Errorf("expected target %q, got %q", target, result.Target)
	}

	if result.Local == "" {
		t.Error("missing local revision")
	}

	if result.Ahead != 1 {
		t.Errorf("expected 1 commit ahead, got %d", result.Ahead)
	}

	if result.Behind != 0 {
		t.Errorf("expected 0 commits behind, got %d", result.Behind)
	}
}

// assertVerbosePlainStatus verifies that verbose diagnostics
// remain separate from the plain status output.
func assertVerbosePlainStatus(t *testing.T, directory string) {
	t.Helper()

	code, out, diag := runCLI(
		directory,
		"status",
		"core",
		"--plain",
		"--verbose",
	)

	if code != exitSuccess {
		t.Fatalf("unexpected exit %d: %q", code, diag)
	}

	want := "core: update available\n"

	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}

	assertStatusContains(t, diag,
		"cache_hit=true ahead=1 behind=0",
	)
}

// TestInteractiveStatusWorkflow verifies failure diagnostics,
// transient progress and verbose completion messages.
func TestInteractiveStatusWorkflow(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("Initial", "Add core")
	f.writeConfiguration()

	ui := display{rich: true}

	var out bytes.Buffer
	var diag bytes.Buffer

	runCore := func(opts options) int {
		out.Reset()
		diag.Reset()

		return ui.runPackage(
			context.Background(),
			f.directory,
			"core",
			&out,
			&diag,
			opts,
		)
	}

	// A missing distribution must produce visible diagnostics.
	code := runCore(options{})

	assertStatusInspectionFailure(
		t,
		code,
		out.String(),
		diag.String(),
	)

	// Create the distribution for successful inspections.
	f.createDistribution(f.extractPackage())

	// Standard interactive mode keeps progress transient.
	code = runCore(options{})

	if code != exitSuccess {
		t.Fatalf("unexpected exit %d: %q", code, diag.String())
	}

	assertTransientStatusProgress(t, diag.String())
	assertInteractiveStatusOutput(t, out.String())

	// Verbose mode preserves completed progress messages.
	code = runCore(options{verbose: true})

	if code != exitSuccess {
		t.Fatalf("unexpected verbose exit %d: %q", code, diag.String())
	}

	assertVerboseStatusProgress(t, diag.String())
	assertInteractiveStatusOutput(t, out.String())
}

// assertStatusInspectionFailure verifies that failed inspections
// produce diagnostics without writing a successful report.
func assertStatusInspectionFailure(
	t *testing.T,
	code int,
	output string,
	diagnostics string,
) {
	t.Helper()

	if code != exitFailure {
		t.Fatalf("expected failure, got exit %d", code)
	}

	if output != "" {
		t.Fatalf("unexpected output after failure: %q", output)
	}

	assertStatusContains(t, diagnostics,
		"✗ Inspecting distribution",
		`inspect package "core"`,
	)
}

// statusProgressMessages returns the successful completion
// messages associated with a cached status inspection.
func statusProgressMessages() []string {
	return []string{
		"✓ Configuration loaded",
		"✓ Package resolved",
		"✓ Package extracted from cache",
		"✓ Distribution inspected",
		"✓ Commits counted",
	}
}

// assertTransientStatusProgress verifies that interactive
// progress remains transient without duplicate headings
// or persistent completion messages.
func assertTransientStatusProgress(
	t *testing.T,
	progress string,
) {
	t.Helper()

	if strings.Contains(progress, "NomadeDist") {
		t.Error("unexpected standalone application heading")
	}

	if !strings.Contains(progress, "Inspecting distribution") {
		t.Error("missing interactive progress animation")
	}

	if !strings.Contains(progress, "\r") {
		t.Error("missing interactive progress line reset")
	}

	for _, message := range statusProgressMessages() {
		if strings.Contains(progress, message) {
			t.Errorf("unexpected persistent progress message %q", message)
		}
	}
}

// assertVerboseStatusProgress verifies that verbose mode
// preserves successful completion messages.
func assertVerboseStatusProgress(
	t *testing.T,
	progress string,
) {
	t.Helper()

	assertStatusContains(t, progress, statusProgressMessages()...)
}

// assertInteractiveStatusOutput verifies the final interactive
// status report independently of progress verbosity.
func assertInteractiveStatusOutput(
	t *testing.T,
	output string,
) {
	t.Helper()

	assertStatusContains(t, output,
		"core  ✓ up to date",
		"↑ 0 ahead",
		"↓ 0 behind",
		"✓ Status checked in",
	)
}

// TestRenderPropagatesWriteErrors verifies that rendering
// failures are returned for every supported output format.
func TestRenderPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	writeErr := errors.New("simulated output failure")

	tests := []struct {
		name   string
		ui     display
		opts   options
		result report
	}{
		{
			name:   "plain status",
			result: report{Package: "core"},
		},
		{
			name: "plain preparation",
			result: report{
				Package: "core",
				Ref:     "refs/nomadrelay/prepared/core",
			},
		},
		{
			name: "plain dry run",
			result: report{
				Package: "core",
				Local:   "abcdef1234567890",
				Branch:  "main",
				DryRun:  true,
			},
		},
		{
			name:   "JSON",
			opts:   options{json: true},
			result: report{Package: "core"},
		},
		{
			name:   "rich status",
			ui:     display{rich: true},
			result: report{Package: "core"},
		},
		{
			name: "rich publication",
			ui:   display{rich: true},
			result: report{
				Package: "core",
				Pushed:  true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			writer := failingOutputWriter{
				err: writeErr,
			}

			err := tt.ui.render(
				writer,
				tt.opts,
				tt.result,
				distribution.UpdateAvailable,
				time.Second,
			)

			if !errors.Is(err, writeErr) {
				t.Fatalf(
					"expected write error %v, got %v",
					writeErr,
					err,
				)
			}
		})
	}
}

// TestRichStatusDisplaysBrandedHeading verifies that interactive
// package reports display the shared NomadeDist heading.
func TestRichStatusDisplaysBrandedHeading(t *testing.T) {
	t.Parallel()

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Local:   "c67d24b5",
		Target:  "c67d24b5",
	}

	output := renderStatusForTest(
		t,
		result,
		distribution.UpToDate,
		false,
	)

	assertStatusContains(t, output,
		"NomadeDist  ›  Package status",
	)
}

// TestRichStatusDisplaysPropertyTable verifies package properties
// and abbreviated revisions in a two-column table.
func TestRichStatusDisplaysPropertyTable(t *testing.T) {
	t.Parallel()

	result := report{
		Package: "core",
		Source:  "packages/core",
		Remote:  "github.com/Lakamark/nomad-relay-core.git",
		Branch:  "main",
		Local:   "abc123456789",
		Target:  "def567890123",
		Ahead:   2,
	}

	output := renderStatusForTest(
		t,
		result,
		distribution.UpdateAvailable,
		false,
	)

	normalized := strings.Join(strings.Fields(output), " ")

	assertStatusContains(t, normalized,
		"│ PROPERTY │ VALUE │",
		"│ Source │ packages/core │",
		"│ Repository │ github.com/Lakamark/nomad-relay-core.git │",
		"│ Branch │ main │",
		"│ Local │ abc1234 │",
		"│ Remote │ def5678 │",
	)
}

// TestRichStatusDisplaysDivergenceCounters verifies that both
// Git divergence counters appear in the interactive report.
func TestRichStatusDisplaysDivergenceCounters(t *testing.T) {
	t.Parallel()

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Ahead:   2,
		Behind:  1,
	}

	output := renderStatusForTest(
		t,
		result,
		distribution.UpdateAvailable,
		false,
	)

	assertStatusContains(t, output,
		"↑ 2 ahead    ↓ 1 behind",
	)
}

// renderStatusForTest renders an interactive package report
// with a deterministic execution duration.
func renderStatusForTest(
	t *testing.T,
	result report,
	status distribution.Status,
	color bool,
) string {
	t.Helper()

	ui := display{
		rich:  true,
		color: color,
	}

	var out bytes.Buffer

	err := ui.render(
		&out,
		options{},
		result,
		status,
		time.Second,
	)
	if err != nil {
		t.Fatalf("render package status: %v", err)
	}

	return out.String()
}

// assertStatusContains verifies that every expected fragment
// appears in the supplied output.
func assertStatusContains(
	t *testing.T,
	output string,
	expected ...string,
) {
	t.Helper()

	for _, fragment := range expected {
		if !strings.Contains(output, fragment) {
			t.Errorf("missing %q in %q", fragment, output)
		}
	}
}

// TestRichStatusUninitializedDistribution verifies that an empty
// remote repository is presented without misleading divergence
// counters or an empty remote commit property.
func TestRichStatusUninitializedDistribution(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	result := report{
		Package: "toolkit",
		Source:  "packages/toolkit",
		Remote:  "github.com/Lakamark/nomad-relay-toolkit.git",
		Branch:  "main",
		Local:   "abcdef0123456789abcdef0123456789abcdef01",
		Target:  "",
	}

	var output bytes.Buffer

	err := ui.render(
		&output,
		options{},
		result,
		distribution.NotInitialized,
		820*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("unexpected rendering error: %v", err)
	}

	got := output.String()

	for _, expected := range []string{
		"Package status",
		"toolkit",
		"○ not initialized",
		"packages/toolkit",
		"github.com/Lakamark/nomad-relay-toolkit.git",
		"main",
		"abcdef0",
		"Remote",
		"Not initialized",
		"Remote repository is empty",
		"Status checked in 0.82s",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf(
				"missing expected content %q:\n%s",
				expected,
				got,
			)
		}
	}

	for _, unexpected := range []string{
		"ahead",
		"behind",
		"✗ failed",
		"? unknown",
		"unable to fetch",
		"Counting commits",
	} {
		if strings.Contains(got, unexpected) {
			t.Errorf(
				"unexpected content %q:\n%s",
				unexpected,
				got,
			)
		}
	}

	if strings.Count(got, "Remote repository is empty") != 1 {
		t.Error("expected exactly one empty repository explanation")
	}
}
