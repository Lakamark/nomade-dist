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

// TestStatusJSONColorization verifies that syntax highlighting
// is applied only to pretty JSON when terminal colors are enabled.
//
// JSON presentation must remain independent from rich progress
// indicators and interactive package rendering.
func TestStatusJSONColorization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		pretty    bool
		color     bool
		wantColor bool
	}{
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

	for _, tt := range tests {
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

			output := out.String()

			hasColor := strings.Contains(output, "\x1b[")

			if hasColor != tt.wantColor {
				t.Errorf(
					"expected ANSI colors %t, got %t",
					tt.wantColor,
					hasColor,
				)
			}

			if !tt.wantColor {
				assertJSONFormatting(
					t,
					output,
					result,
					tt.pretty,
				)

				return
			}

			expected, err := json.MarshalIndent(
				result,
				"",
				"  ",
			)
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
