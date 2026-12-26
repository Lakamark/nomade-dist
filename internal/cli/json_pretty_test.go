package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestStatusJSONFormatting verifies that JSON output remains
// compact by default and supports optional indentation.
func TestStatusJSONFormatting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		args   []string
		pretty bool
	}{
		{
			name: "compact JSON",
			args: []string{"core", "--json"},
		},
		{
			name:   "pretty JSON",
			args:   []string{"core", "--json", "--pretty"},
			pretty: true,
		},
		{
			name:   "pretty JSON with reversed flags",
			args:   []string{"--pretty", "--json", "core"},
			pretty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			name, opts, failure := parseCommand("status", tt.args)
			if failure != nil {
				t.Fatalf("unexpected argument error: %+v", failure)
			}

			if name != "core" || !opts.json {
				t.Fatalf("unexpected arguments: %q %+v", name, opts)
			}

			result := report{
				Package: "core",
				Branch:  "main",
				Status:  distribution.UpToDate.String(),
				Cached:  true,
			}

			var out bytes.Buffer
			ui := display{}

			err := ui.render(
				&out,
				opts,
				result,
				distribution.UpToDate,
				0,
			)
			if err != nil {
				t.Fatalf("render JSON: %v", err)
			}

			assertJSONFormatting(t, out.String(), result, tt.pretty)

		})
	}
}

// TestPrettyRequiresJSON verifies that pretty formatting
// cannot be requested without JSON output.
func TestPrettyRequiresJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "pretty without JSON",
			args: []string{"core", "--pretty"},
		},
		{
			name: "pretty with plain output",
			args: []string{"core", "--plain", "--pretty"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, failure := parseCommand("status", tt.args)

			if failure == nil {
				t.Fatal("expected pretty without JSON to be rejected")
			}

			if failure.kind != prettyRequiresJSON {
				t.Errorf(
					"expected prettyRequiresJSON, got %v",
					failure.kind,
				)
			}
		})
	}
}

// TestInventoryJSONFormatting verifies that inventory arrays
// support compact and indented JSON output.
func TestInventoryJSONFormatting(t *testing.T) {
	t.Parallel()

	rows := []item{
		{
			Package: "core",
			Source:  "packages/core",
			Branch:  "main",
		},
		{
			Package: "toolkit",
			Source:  "packages/toolkit",
			Branch:  "main",
		},
	}

	ui := display{}

	for _, pretty := range []bool{false, true} {
		name := "compact"
		if pretty {
			name = "pretty"
		}

		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer

			opts := options{
				json:   true,
				pretty: pretty,
			}

			if err := ui.writeInventory(&out, opts, rows); err != nil {
				t.Fatalf("write inventory: %v", err)
			}

			assertJSONFormatting(t, out.String(), rows, pretty)
		})
	}
}

// TestDoctorJSONFormatting verifies that diagnostic arrays
// preserve successful and failed checks in both JSON formats.
func TestDoctorJSONFormatting(t *testing.T) {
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
			Detail: "Missing configuration",
		},
	}

	ui := display{}

	for _, pretty := range []bool{false, true} {
		name := "compact"
		if pretty {
			name = "pretty"
		}

		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer

			opts := options{
				json:   true,
				pretty: pretty,
			}

			if err := ui.writeDoctorResults(&out, checks, opts); err != nil {
				t.Fatalf("write doctor results: %v", err)
			}

			assertJSONFormatting(t, out.String(), checks, pretty)
		})
	}
}

// TestWriteJSONPropagatesWriteErrors verifies that encoding
// failures caused by the destination writer are returned.
func TestWriteJSONPropagatesWriteErrors(t *testing.T) {
	t.Parallel()

	expected := errors.New("JSON output write failure")

	writer := failingOutputWriter{
		err: expected,
	}

	result := report{
		Package: "core",
		Branch:  "main",
	}

	for _, pretty := range []bool{false, true} {
		name := "compact"
		if pretty {
			name = "pretty"
		}

		t.Run(name, func(t *testing.T) {
			err := writeJSON(writer, result, pretty)

			if !errors.Is(err, expected) {
				t.Fatalf("expected %v, got %v", expected, err)
			}
		})
	}
}

// assertJSONFormatting verifies the exact JSON representation,
// including indentation and the terminating newline.
func assertJSONFormatting(
	t *testing.T,
	output string,
	value any,
	pretty bool,
) {
	t.Helper()

	var expected []byte
	var err error

	if pretty {
		expected, err = json.MarshalIndent(value, "", "  ")
	} else {
		expected, err = json.Marshal(value)
	}

	if err != nil {
		t.Fatalf("build expected JSON: %v", err)
	}

	want := string(expected) + "\n"

	if output != want {
		t.Errorf(
			"unexpected JSON formatting\nwant: %q\ngot:  %q",
			want,
			output,
		)
	}
}
