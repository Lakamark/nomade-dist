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

func TestStatusOptions(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"--plain", "--json", "core"},
		{"--verbose"},
		{"core", "--unknown"},
		{"core", "other"},
	} {
		if _, _, ok := parsePackageOptions(args); ok {
			t.Errorf("unexpectedly accepted %q", args)
		}
	}

	name, opts, ok := parsePackageOptions([]string{"--verbose", "core", "--no-color"})
	if !ok || name != "core" || !opts.verbose || !opts.noColor {
		t.Fatalf("unexpected options: %q %+v", name, opts)
	}

	code, out, diag := runCLI(t.TempDir(), "status", "--help")
	if code != 0 || diag != "" || !strings.Contains(out, "--json") {
		t.Fatalf("unexpected help: %d %q %q", code, out, diag)
	}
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

func TestStatusPresentation(t *testing.T) {
	t.Parallel()

	for _, status := range []distribution.Status{
		distribution.UpToDate, distribution.UpdateAvailable, distribution.DistributionAhead,
		distribution.Diverged, distribution.Unrelated,
	} {
		for _, color := range []bool{false, true} {
			ui := display{rich: true, color: color}
			var buf bytes.Buffer
			result := report{Package: "core", Branch: "main", Source: "a\x1bb", Local: "12345678", Ahead: 2}
			if err := ui.render(&buf, options{}, result, status, time.Second); err != nil {
				t.Fatal(err)
			}
			out := buf.String()
			if strings.Contains(out, "\033[") != color || strings.Contains(out, "a\x1b") {
				t.Fatalf("unexpected control sequences: %q", out)
			}
			for _, want := range []string{status.String(), "1234567 ", "ahead 2", "1.00s"} {
				if !strings.Contains(out, want) {
					t.Errorf("missing %q in %q", want, out)
				}
			}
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
	for _, want := range []string{"✓ Package extracted from cache", "✓ Distribution inspected", "✓ Commits counted"} {
		if !strings.Contains(diag.String(), want) {
			t.Errorf("missing %q from %q", want, diag.String())
		}
	}
	for _, want := range []string{"core  ✓ up to date", "ahead 0", "behind 0", "Completed in"} {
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
