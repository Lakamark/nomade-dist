package cli

import (
	"bytes"
	"os"
	"testing"
)

// TestResolveDisplay verifies presentation policy independently
// from operating system terminal detection.
func TestResolveDisplay(t *testing.T) {
	tests := []struct {
		name               string
		opts               options
		outputTerminal     bool
		diagnosticTerminal bool
		ansi               bool
		noColor            string
		term               string
		ci                 string
		wantRich           bool
		wantColor          bool
	}{
		{
			name:               "interactive ANSI terminal",
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			wantRich:           true,
			wantColor:          true,
		},
		{
			name:               "interactive terminal without ANSI",
			outputTerminal:     true,
			diagnosticTerminal: true,
			wantRich:           true,
		},
		{
			name:               "interactive terminal with no-color",
			opts:               options{noColor: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			wantRich:           true,
		},
		{
			name:               "plain output",
			opts:               options{plain: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
		},
		{
			name:               "compact JSON",
			opts:               options{json: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
		},
		{
			name:               "interactive pretty JSON",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			wantColor:          true,
		},
		{
			name: "pretty JSON with no-color",
			opts: options{
				json:    true,
				pretty:  true,
				noColor: true,
			},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
		},
		{
			name:               "pretty JSON with NO_COLOR",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			noColor:            "1",
		},
		{
			name:               "pretty JSON with dumb terminal",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			term:               "dumb",
		},
		{
			name:               "pretty JSON in CI",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			ci:                 "true",
		},
		{
			name:               "pretty JSON without ANSI",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: true,
		},
		{
			name:               "pretty JSON redirected stdout",
			opts:               options{json: true, pretty: true},
			outputTerminal:     false,
			diagnosticTerminal: true,
			ansi:               true,
		},
		{
			name:               "pretty JSON redirected stderr",
			opts:               options{json: true, pretty: true},
			outputTerminal:     true,
			diagnosticTerminal: false,
			ansi:               true,
			wantColor:          true,
		},
		{
			name:               "pretty JSON redirected streams",
			opts:               options{json: true, pretty: true},
			outputTerminal:     false,
			diagnosticTerminal: false,
			ansi:               true,
		},
		{
			name:               "standard output redirected stderr",
			outputTerminal:     true,
			diagnosticTerminal: false,
			ansi:               true,
		},
		{
			name:               "standard output in CI",
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			ci:                 "true",
		},
		{
			name:               "standard output with NO_COLOR",
			outputTerminal:     true,
			diagnosticTerminal: true,
			ansi:               true,
			noColor:            "1",
			wantRich:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.noColor)
			t.Setenv("TERM", tt.term)
			t.Setenv("CI", tt.ci)

			got := resolveDisplay(
				tt.opts,
				tt.outputTerminal,
				tt.diagnosticTerminal,
				tt.ansi,
			)

			want := display{
				rich:  tt.wantRich,
				color: tt.wantColor,
			}

			if got != want {
				t.Errorf(
					"unexpected display capabilities\nwant: %+v\ngot:  %+v",
					want,
					got,
				)
			}
		})
	}
}

// TestDetectDisplayPrettyJSONBuffer verifies that in-memory
// destinations never receive terminal presentation capabilities.
func TestDetectDisplayPrettyJSONBuffer(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("CI", "")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	opts := options{
		json:   true,
		pretty: true,
	}

	got := detectDisplay(&stdout, &stderr, opts)

	if got.rich || got.color {
		t.Fatalf(
			"unexpected presentation for memory buffer: %+v",
			got,
		)
	}
}

// TestDetectDisplayPrettyJSONFile verifies that redirected
// JSON files never enable ANSI colors or rich presentation.
func TestDetectDisplayPrettyJSONFile(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("CI", "")

	file, err := os.CreateTemp(t.TempDir(), "report-*.json")
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	opts := options{
		json:   true,
		pretty: true,
	}

	got := detectDisplay(file, os.Stderr, opts)

	if got.rich || got.color {
		t.Fatalf(
			"unexpected presentation for redirected file: %+v",
			got,
		)
	}
}

// TestDetectDisplayPrettyJSONPipe verifies that piped JSON
// remains free of terminal presentation capabilities.
func TestDetectDisplayPrettyJSONPipe(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("CI", "")

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer reader.Close()
	defer writer.Close()

	opts := options{
		json:   true,
		pretty: true,
	}

	got := detectDisplay(writer, os.Stderr, opts)

	if got.rich || got.color {
		t.Fatalf(
			"unexpected presentation for pipe: %+v",
			got,
		)
	}
}
