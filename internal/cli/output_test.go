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

func (w failingOutputWriter) Write(_ []byte) (int, error) {
	return 0, w.err
}

func TestStatusRedirectedOutput(t *testing.T) {
	t.Parallel()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	if detectDisplay(w, w, options{}).rich {
		t.Fatal("pipe must use plain output")
	}
	var buf bytes.Buffer
	ui := display{}
	ui.startStep(context.Background(), &buf, "Loading")("Done", nil)
	err = ui.render(&buf, options{}, report{Package: "core"}, distribution.UpToDate, 0)
	if err != nil || buf.String() != "core: up to date\n" {
		t.Fatalf("unexpected redirected output: %q %v", buf.String(), err)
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

			testStatusPresentation(t, status, false)
			testStatusPresentation(t, status, true)
		})
	}
}

// testStatusPresentation checks formatting, abbreviated revisions
// and terminal control sequence handling for a single status.
func testStatusPresentation(
	t *testing.T,
	status distribution.Status,
	color bool,
) {
	t.Helper()

	ui := display{
		rich:  true,
		color: color,
	}

	result := report{
		Package: "core",
		Branch:  "main",
		Source:  "a\x1bb",
		Local:   "12345678",
		Ahead:   2,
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
		t.Fatal(err)
	}

	output := out.String()

	if strings.Contains(output, "\033[") != color {
		t.Errorf("unexpected color mode: %q", output)
	}

	if strings.Contains(output, "a\x1b") {
		t.Errorf("unsafe control sequence: %q", output)
	}

	expected := []string{
		status.String(),
		"1234567 ",
		"↑ 2 ahead",
		"1.00s",
	}

	for _, want := range expected {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in %q", want, output)
		}
	}
}

func TestStatusRemoteLabel(t *testing.T) {
	t.Parallel()

	if got := remoteLabel("https://user:secret@example.com/team/core.git?token=x#secret"); got != "example.com/team/core.git" {
		t.Fatalf("unexpected remote label: %q", got)
	}
	for _, raw := range []string{"../local", "user@host:path", "https://%zz"} {
		if remoteLabel(raw) != "" {
			t.Errorf("expected omitted remote for %q", raw)
		}
	}
}

func TestStatusProgressStops(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ui := display{rich: true}
	finish := ui.startStep(ctx, &buf, "Extracting")
	finish("Extracted", nil)
	finish = ui.startStep(ctx, &buf, "Inspecting")
	cancel()
	finish("", ctx.Err())
	if !strings.Contains(buf.String(), "✓ Extracted") || !strings.HasSuffix(buf.String(), "✗ Inspecting\n") {
		t.Fatalf("unexpected progress: %q", buf.String())
	}
}

func TestStatusJSONReportsColdAndWarmCache(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial package")
	target := f.extractPackage()
	f.createDistribution(target)
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()

	for _, warm := range []bool{false, true} {
		code, out, diag := runCLI(f.directory, "status", "--json", "core")
		if code != 0 || diag != "" {
			t.Fatalf("unexpected exit %d: %q", code, diag)
		}
		var result report
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		if result.Status != "update available" || result.Cached != warm || result.Target != target ||
			result.Local == "" || result.Ahead != 1 || result.Behind != 0 {
			t.Fatalf("unexpected report: %+v", result)
		}
	}

	code, out, diag := runCLI(f.directory, "status", "core", "--plain", "--verbose")
	if code != 0 || out != "core: update available\n" || !strings.Contains(diag, "cache_hit=true ahead=1 behind=0") {
		t.Fatalf("unexpected verbose result: %d %q %q", code, out, diag)
	}
}

func TestInteractiveStatusWorkflow(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Add core")
	f.writeConfiguration()
	ui := display{rich: true}
	var out, diag bytes.Buffer
	runCore := func() int {
		out.Reset()
		diag.Reset()
		return ui.runPackage(context.Background(), f.directory, "core", &out, &diag, options{})
	}

	if code := runCore(); code != exitFailure || out.Len() != 0 ||
		!strings.Contains(diag.String(), "✗ Inspecting distribution") ||
		!strings.Contains(diag.String(), `inspect package "core"`) {
		t.Fatalf("unexpected failure report: %d %q %q", code, out.String(), diag.String())
	}

	f.createDistribution(f.extractPackage())
	if code := runCore(); code != exitSuccess {
		t.Fatalf("unexpected exit %d: %q", code, diag.String())
	}

	expectedProgress := []string{
		"✓ Package extracted from cache",
		"✓ Distribution inspected",
		"✓ Commits counted",
	}

	for _, want := range expectedProgress {
		if !strings.Contains(diag.String(), want) {
			t.Errorf("missing %q from %q", want, diag.String())
		}
	}

	expectedOutput := []string{
		"core  ✓ up to date",
		"↑ 0 ahead",
		"↓ 0 behind",
		"✓ Status checked in",
	}

	for _, want := range expectedOutput {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q from %q", want, out.String())
		}
	}
}

// TestRenderPropagatesWriteErrors verifies that rendering failures
// are returned to the caller for every supported output format.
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

			err := tt.ui.render(
				failingOutputWriter{err: writeErr},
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
// package status reports display the shared NomadeDist heading.
func TestRichStatusDisplaysBrandedHeading(t *testing.T) {
	t.Parallel()

	ui := display{rich: true}

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Local:   "c67d24b5",
		Target:  "c67d24b5",
	}

	var out bytes.Buffer

	err := ui.render(
		&out,
		options{},
		result,
		distribution.UpToDate,
		time.Second,
	)
	if err != nil {
		t.Fatalf("render package status: %v", err)
	}

	expected := "NomadeDist  ›  Package status"

	if !strings.Contains(out.String(), expected) {
		t.Errorf("missing status heading %q", expected)
	}
}

// TestRichStatusDisplaysPropertyTable verifies that interactive
// status reports present package properties and abbreviated
// revisions in a two-column table.
func TestRichStatusDisplaysPropertyTable(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	result := report{
		Package: "core",
		Source:  "packages/core",
		Remote:  "github.com/Lakamark/nomad-relay-core.git",
		Branch:  "main",
		Local:   "abc123456789",
		Target:  "def567890123",
		Ahead:   2,
	}

	var out bytes.Buffer

	err := ui.render(
		&out,
		options{},
		result,
		distribution.UpdateAvailable,
		time.Second,
	)
	if err != nil {
		t.Fatalf("render package status: %v", err)
	}

	output := strings.Join(strings.Fields(out.String()), " ")

	expectedRows := []string{
		"│ PROPERTY │ VALUE │",
		"│ Source │ packages/core │",
		"│ Repository │ github.com/Lakamark/nomad-relay-core.git │",
		"│ Branch │ main │",
		"│ Local │ abc1234 │",
		"│ Remote │ def5678 │",
	}

	for _, expected := range expectedRows {
		if !strings.Contains(output, expected) {
			t.Errorf("missing status property row %q", expected)
		}
	}
}

func TestRichStatusDisplaysDivergenceCounters(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	d := display{
		rich:  true,
		color: false,
	}

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Ahead:   2,
		Behind:  1,
	}

	err := d.render(
		&out,
		options{},
		result,
		distribution.UpdateAvailable,
		time.Second,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := "↑ 2 ahead    ↓ 1 behind"

	if !strings.Contains(out.String(), want) {
		t.Errorf("expected divergence counters %q in %q", want, out.String())
	}
}
