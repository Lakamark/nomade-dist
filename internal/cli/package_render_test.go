package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestRenderPackageReportsStatusWriteFailure verifies that
// an output failure returns a non-zero exit code and reports
// the failure through the diagnostic stream.
func TestRenderPackageReportsStatusWriteFailure(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer

	writeErr := errors.New("simulated output failure")

	cmd := &packageCommand{
		ui:        display{},
		stdout:    failingOutputWriter{err: writeErr},
		stderr:    &stderr,
		status:    distribution.UpToDate,
		startedAt: time.Now(),

		result: report{
			Package: "core",
			Local:   "abcdef1234567890",
			Target:  "abcdef1234567890",
		},
	}

	code := cmd.renderPackage()

	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const want = "write status: simulated output failure\n"

	if stderr.String() != want {
		t.Errorf(
			"expected diagnostic %q, got %q",
			want,
			stderr.String(),
		)
	}

	if cmd.result.Pushed {
		t.Error("unexpected publication state")
	}
}

// TestRenderPackageReportsVerifiedPublicationWriteFailure verifies
// that an output failure does not conceal a successful publication
// or alter the verified publication state.
func TestRenderPackageReportsVerifiedPublicationWriteFailure(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer

	writeErr := errors.New("simulated output failure")

	const commit = "abcdef1234567890"

	cmd := &packageCommand{
		ui:        display{},
		stdout:    failingOutputWriter{err: writeErr},
		stderr:    &stderr,
		status:    distribution.UpdateAvailable,
		startedAt: time.Now(),

		result: report{
			Package: "core",
			Local:   commit,
			Target:  commit,
			Pushed:  true,
			Ahead:   0,
			Behind:  0,
		},
	}

	// Preserve the verified state before rendering.
	before := cmd.result

	code := cmd.renderPackage()

	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const want = "published and verified, but output failed: simulated output failure\n"

	if stderr.String() != want {
		t.Errorf(
			"expected diagnostic %q, got %q",
			want,
			stderr.String(),
		)
	}

	// Rendering must preserve the complete publication report.
	if cmd.result != before {
		t.Errorf(
			"publication state changed: expected %+v, got %+v",
			before,
			cmd.result,
		)
	}
}

// TestRenderPackageReportsJSONWriteFailure verifies that JSON
// encoding failures preserve the operation state and produce
// the appropriate diagnostic.
func TestRenderPackageReportsJSONWriteFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		pushed bool
		want   string
	}{
		{
			name:   "status report",
			pushed: false,
			want:   "write status: simulated JSON failure\n",
		},
		{
			name:   "verified publication",
			pushed: true,
			want:   "published and verified, but output failed: simulated JSON failure\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			writeErr := errors.New("simulated JSON failure")

			cmd := &packageCommand{
				ui:        display{},
				stdout:    failingOutputWriter{err: writeErr},
				stderr:    &stderr,
				status:    distribution.UpdateAvailable,
				startedAt: time.Now(),

				options: options{
					json: true,
				},

				result: report{
					Package: "core",
					Local:   "abcdef1234567890",
					Target:  "abcdef1234567890",
					Pushed:  tt.pushed,
				},
			}

			before := cmd.result

			code := cmd.renderPackage()

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			if stderr.String() != tt.want {
				t.Errorf(
					"expected diagnostic %q, got %q",
					tt.want,
					stderr.String(),
				)
			}

			if cmd.result != before {
				t.Errorf(
					"report changed: expected %+v, got %+v",
					before,
					cmd.result,
				)
			}
		})
	}
}

// TestRenderPackageVerbosePreservesReport verifies that verbose
// diagnostics remain separate from the primary output and that
// successful rendering preserves the original package report.
func TestRenderPackageVerbosePreservesReport(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := &packageCommand{
		ui:        display{},
		stdout:    &stdout,
		stderr:    &stderr,
		status:    distribution.UpdateAvailable,
		startedAt: time.Now(),

		options: options{
			verbose: true,
		},

		result: report{
			Package: "core",
			Source:  "packages/core",
			Remote:  "example.com/core.git",
			Branch:  "main",
			Local:   "abcdef1234567890",
			Target:  "1234567890abcdef",
			Cached:  true,
			Ahead:   3,
			Behind:  0,
		},
	}

	before := cmd.result

	code := cmd.renderPackage()

	if code != exitSuccess {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitSuccess,
			code,
		)
	}

	// Standard output contains only the package status.
	wantOutput := "core: " + distribution.UpdateAvailable.String() + "\n"

	if stdout.String() != wantOutput {
		t.Errorf(
			"expected output %q, got %q",
			wantOutput,
			stdout.String(),
		)
	}

	// Technical diagnostics belong exclusively to stderr.
	const wantDiagnostics = "local=abcdef1234567890 " +
		"remote=1234567890abcdef " +
		"cache_hit=true ahead=3 behind=0\n"

	if stderr.String() != wantDiagnostics {
		t.Errorf(
			"expected diagnostics %q, got %q",
			wantDiagnostics,
			stderr.String(),
		)
	}

	// Rendering must preserve the original report.
	if cmd.result != before {
		t.Errorf(
			"report changed: expected %+v, got %+v",
			before,
			cmd.result,
		)
	}
}

// TestRenderPackageFailureAfterRealPublication verifies that
// an output failure cannot undo a verified publication.
//
// The remote branch must contain the prepared commit and all
// temporary publication references must have been removed.
func TestRenderPackageFailureAfterRealPublication(t *testing.T) {
	f := newPublicationFixture(t)

	ctx := context.Background()

	var stderr bytes.Buffer

	writeErr := errors.New("simulated output failure")

	// Execute the complete publication command against the
	// isolated local distribution repository.
	code := run(
		ctx,
		f.directory,
		[]string{"publish", "core", "--yes"},
		failingOutputWriter{err: writeErr},
		&stderr,
	)

	// The command must report the output failure.
	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const want = "published and verified, but output failed: simulated output failure\n"

	if stderr.String() != want {
		t.Errorf(
			"expected diagnostic %q, got %q",
			want,
			stderr.String(),
		)
	}

	// Verify that the remote branch contains the published commit.
	remote, err := f.repository.Run(
		ctx,
		"--git-dir=../distribution.git",
		"rev-parse",
		"refs/heads/main",
	)
	if err != nil {
		t.Fatalf("read remote branch: %v", err)
	}

	if remote != f.prepared {
		t.Fatalf(
			"expected published commit %s, got %s",
			f.prepared,
			remote,
		)
	}

	// The distribution must have advanced beyond its original state.
	if remote == f.original {
		t.Fatal("remote distribution was not updated")
	}

	// Verify that publication cleanup completed.
	references, err := f.repository.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/nomadrelay/prepared/",
		"refs/nomadrelay/preparation-meta/",
		"refs/nomadrelay/fetch/",
	)
	if err != nil {
		t.Fatalf("inspect remaining references: %v", err)
	}

	if references != "" {
		t.Fatalf(
			"unexpected remaining references: %q",
			references,
		)
	}
}
