package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// jsonColorizationCase defines a JSON presentation scenario
// shared across command rendering tests.
type jsonColorizationCase struct {
	name      string
	pretty    bool
	color     bool
	wantColor bool
}

// jsonColorizationCases returns the supported combinations
// of JSON formatting and terminal color capabilities.
//
// Each invocation returns an independent collection so tests
// can execute in parallel without sharing mutable state.
func jsonColorizationCases() []jsonColorizationCase {
	return []jsonColorizationCase{
		{
			name: "compact JSON without colors",
		},
		{
			name:  "compact JSON with color support",
			color: true,
		},
		{
			name:   "pretty JSON without colors",
			pretty: true,
		},
		{
			name:      "pretty JSON with color support",
			pretty:    true,
			color:     true,
			wantColor: true,
		},
	}
}

// TestStatusJSONColorization verifies that syntax highlighting
// is applied only to pretty JSON when terminal colors are enabled.
//
// JSON presentation must remain independent from rich progress
// indicators and interactive package rendering.
func TestStatusJSONColorization(t *testing.T) {
	t.Parallel()

	for _, tt := range jsonColorizationCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ui := display{
				rich:  false,
				color: tt.color,
			}

			opts := options{
				json:   true,
				pretty: tt.pretty,
			}

			result := report{
				Package: "core",
				Source:  "packages/core",
				Branch:  "main",
				Status:  distribution.UpToDate.String(),
				Cached:  true,
				Ahead:   2,
				Behind:  0,
			}

			var out bytes.Buffer

			err := ui.render(
				&out,
				opts,
				result,
				distribution.UpToDate,
				0,
			)
			if err != nil {
				t.Fatalf("render JSON report: %v", err)
			}

			assertJSONColorization(
				t,
				out.String(),
				result,
				tt.pretty,
				tt.wantColor,
			)

		})
	}
}

// TestRenderJSONPropagatesColoredWriteErrors verifies that
// destination write failures are returned after successful
// JSON encoding and syntax highlighting.
func TestRenderJSONPropagatesColoredWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("colored JSON output write failure")

	writer := failingOutputWriter{
		err: expected,
	}

	ui := display{
		color: true,
	}

	opts := options{
		json:   true,
		pretty: true,
	}

	result := report{
		Package: "core",
		Branch:  "main",
		Cached:  true,
	}

	err := ui.renderJSON(writer, result, opts)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

// TestRenderJSONPropagatesEncodingErrors verifies that an
// unsupported JSON value produces an encoding error without
// writing partial or highlighted output to the destination.
func TestRenderJSONPropagatesEncodingErrors(t *testing.T) {
	t.Parallel()

	ui := display{
		color: true,
	}

	opts := options{
		json:   true,
		pretty: true,
	}

	var out bytes.Buffer

	unsupported := make(chan int)

	err := ui.renderJSON(&out, unsupported, opts)

	var expected *json.UnsupportedTypeError

	if !errors.As(err, &expected) {
		t.Fatalf("expected unsupported JSON type error, got %v", err)
	}

	if out.Len() != 0 {
		t.Errorf(
			"unexpected output after encoding failure: %q",
			out.String(),
		)
	}
}

// TestStatusJSONColorizationPropagatesWriteErrors verifies
// that the package report renderer preserves destination
// write errors when colored JSON output is requested.
func TestStatusJSONColorizationPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("status JSON output write failure")

	writer := failingOutputWriter{
		err: expected,
	}

	ui := display{
		color: true,
	}

	opts := options{
		json:   true,
		pretty: true,
	}

	result := report{
		Package: "core",
		Source:  "packages/core",
		Branch:  "main",
		Cached:  true,
	}

	err := ui.render(
		writer,
		opts,
		result,
		distribution.UpToDate,
		0,
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

// TestDoctorJSONColorization verifies that diagnostic reports
// receive syntax highlighting only when pretty JSON and
// terminal colors are both enabled.
//
// Successful and failed checks must preserve their original
// JSON representation regardless of presentation settings.
func TestDoctorJSONColorization(t *testing.T) {
	t.Parallel()

	checks := []check{
		{
			Name:   "Git",
			OK:     true,
			Detail: "Available",
		},
		{
			Name:   "Configuration",
			OK:     false,
			Detail: "Unable to load nomade-dist.json",
		},
	}

	for _, tt := range jsonColorizationCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ui := display{
				rich:  false,
				color: tt.color,
			}

			opts := options{
				json:   true,
				pretty: tt.pretty,
			}

			var out bytes.Buffer

			err := ui.writeDoctorResults(&out, checks, opts)
			if err != nil {
				t.Fatalf("render doctor JSON: %v", err)
			}

			assertJSONColorization(
				t,
				out.String(),
				checks,
				tt.pretty,
				tt.wantColor,
			)

		})
	}
}

// TestDoctorJSONColorizationPropagatesWriteErrors verifies
// that diagnostic rendering preserves destination write
// failures when colored JSON output is requested.
func TestDoctorJSONColorizationPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("doctor JSON output write failure")

	writer := failingOutputWriter{
		err: expected,
	}

	ui := display{
		color: true,
	}

	opts := options{
		json:   true,
		pretty: true,
	}

	checks := []check{
		{
			Name:   "Git",
			OK:     true,
			Detail: "Available",
		},
	}

	err := ui.writeDoctorResults(writer, checks, opts)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

// TestInventoryJSONColorization verifies that list and status
// inventory reports receive syntax highlighting only when
// pretty JSON and terminal colors are both enabled.
//
// Package metadata, preparation information and inspection
// results must preserve their original JSON representation.
func TestInventoryJSONColorization(t *testing.T) {
	t.Parallel()

	commands := []struct {
		name string
		all  bool
		rows []item
	}{
		{
			name: "list",
			rows: []item{
				{
					Package: "core",
					Source:  "packages/core",
					Branch:  "main",
					State:   "prepared",
				},
				{
					Package: "toolkit",
					Source:  "packages/toolkit",
					Branch:  "main",
				},
			},
		},
		{
			name: "status all",
			all:  true,
			rows: []item{
				{
					Package: "core",
					Source:  "packages/core",
					Branch:  "main",
					Status:  "up to date",
				},
				{
					Package: "toolkit",
					Source:  "packages/toolkit",
					Branch:  "main",
					Status:  "update available",
				},
				{
					Package: "skeleton",
					Source:  "packages/skeleton",
					Branch:  "main",
					Error:   "inspection failed",
				},
			},
		},
	}

	for _, command := range commands {
		t.Run(command.name, func(t *testing.T) {
			t.Parallel()

			for _, format := range jsonColorizationCases() {
				t.Run(format.name, func(t *testing.T) {
					t.Parallel()

					ui := display{
						color: format.color,
					}

					opts := options{
						json:   true,
						pretty: format.pretty,
						all:    command.all,
					}

					var out bytes.Buffer

					err := ui.writeInventory(
						&out,
						opts,
						command.rows,
					)
					if err != nil {
						t.Fatalf("render inventory JSON: %v", err)
					}

					assertJSONColorization(
						t,
						out.String(),
						command.rows,
						format.pretty,
						format.wantColor,
					)
				})
			}
		})
	}
}

// TestInventoryJSONColorizationPropagatesWriteErrors verifies
// that list and status inventory reports preserve destination
// write failures when colored JSON output is requested.
func TestInventoryJSONColorizationPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		all  bool
	}{
		{
			name: "list",
		},
		{
			name: "status all",
			all:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			expected := errors.New(
				"inventory JSON output write failure",
			)

			writer := failingOutputWriter{
				err: expected,
			}

			ui := display{
				color: true,
			}

			opts := options{
				json:   true,
				pretty: true,
				all:    tt.all,
			}

			rows := []item{
				{
					Package: "core",
					Source:  "packages/core",
					Branch:  "main",
				},
			}

			err := ui.writeInventory(writer, opts, rows)

			if !errors.Is(err, expected) {
				t.Fatalf("expected %v, got %v", expected, err)
			}
		})
	}
}

// TestDiscardJSONColorization verifies that successful discard
// reports receive syntax highlighting only when pretty JSON
// and terminal colors are both enabled.
//
// The complete discarded commit and package information must
// be preserved across all JSON presentation formats.
func TestDiscardJSONColorization(t *testing.T) {
	t.Parallel()

	const (
		name   = "core"
		commit = "0123456789abcdef0123456789abcdef01234567"
	)

	expected := map[string]string{
		"package":          name,
		"status":           "discarded",
		"discarded_commit": commit,
	}

	for _, tt := range jsonColorizationCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ui := display{
				color: tt.color,
			}

			opts := options{
				json:   true,
				pretty: tt.pretty,
			}

			var out bytes.Buffer

			err := ui.writeDiscardResult(
				&out,
				name,
				commit,
				opts,
			)
			if err != nil {
				t.Fatalf("render discard JSON: %v", err)
			}

			assertJSONColorization(
				t,
				out.String(),
				expected,
				tt.pretty,
				tt.wantColor,
			)
		})
	}
}

// TestDiscardJSONColorizationPropagatesWriteErrors verifies
// that discard rendering preserves destination write failures
// when colored JSON output is requested.
func TestDiscardJSONColorizationPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("discard JSON output write failure")

	writer := failingOutputWriter{
		err: expected,
	}

	ui := display{
		color: true,
	}

	opts := options{
		json:   true,
		pretty: true,
	}

	err := ui.writeDiscardResult(
		writer,
		"core",
		"0123456789abcdef0123456789abcdef01234567",
		opts,
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

// TestReviewJSONColorization verifies that review plans and
// completed review operations receive syntax highlighting
// only when pretty JSON and terminal colors are both enabled.
//
// Dry-run reports must preserve the absence of review_commit,
// while completed reports must include the published revision.
func TestReviewJSONColorization(t *testing.T) {
	t.Parallel()

	reports := []struct {
		name   string
		result reviewReport
	}{
		{
			name: "dry run",
			result: reviewReport{
				Package: "core",
				Base:    "main",
				Remote:  "1111111111111111111111111111111111111111",
				Local:   "2222222222222222222222222222222222222222",
				Branch:  "review/core",
				Merge:   true,
				DryRun:  true,
			},
		},
		{
			name: "published review",
			result: reviewReport{
				Package: "core",
				Base:    "main",
				Remote:  "1111111111111111111111111111111111111111",
				Local:   "2222222222222222222222222222222222222222",
				Branch:  "review/core",
				Merge:   false,
				DryRun:  false,
				Tip:     "3333333333333333333333333333333333333333",
			},
		},
	}

	for _, report := range reports {
		t.Run(report.name, func(t *testing.T) {
			t.Parallel()

			for _, tt := range jsonColorizationCases() {
				t.Run(tt.name, func(t *testing.T) {
					t.Parallel()

					var out bytes.Buffer

					cmd := packageCommand{
						stdout: &out,
						ui: display{
							color: tt.color,
						},
						options: options{
							json:   true,
							pretty: tt.pretty,
							review: true,
							dryRun: report.result.DryRun,
						},
					}

					err := cmd.writeReviewResult(report.result)
					if err != nil {
						t.Fatalf("render review JSON: %v", err)
					}

					assertJSONColorization(
						t,
						out.String(),
						report.result,
						tt.pretty,
						tt.wantColor,
					)
				})
			}
		})
	}
}

// TestReviewJSONColorizationPropagatesWriteErrors verifies
// that review rendering preserves destination write failures
// when colored JSON output is requested.
func TestReviewJSONColorizationPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("review JSON output write failure")

	cmd := packageCommand{
		stdout: failingOutputWriter{
			err: expected,
		},
		ui: display{
			color: true,
		},
		options: options{
			json:   true,
			pretty: true,
			review: true,
		},
	}

	result := reviewReport{
		Package: "core",
		Base:    "main",
		Branch:  "review/core",
		Tip:     "3333333333333333333333333333333333333333",
	}

	err := cmd.writeReviewResult(result)

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

// assertJSONColorization verifies JSON formatting and conditional
// syntax highlighting while preserving the output contract.
func assertJSONColorization(
	t *testing.T,
	output string,
	value any,
	pretty bool,
	wantColor bool,
) {
	t.Helper()

	hasColor := strings.Contains(output, "\x1b[")

	if hasColor != wantColor {
		t.Errorf(
			"expected ANSI colors %t, got %t",
			wantColor,
			hasColor,
		)
	}

	if !wantColor {
		assertJSONFormatting(t, output, value, pretty)

		return
	}

	expected, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("build expected JSON: %v", err)
	}

	expected = append(expected, '\n')

	want := terminalui.ColorizeJSON(expected)

	if output != want {
		t.Errorf(
			"unexpected highlighted JSON\nwant: %q\ngot:  %q",
			want,
			output,
		)
	}
}
