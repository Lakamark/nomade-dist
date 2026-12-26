package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// TestPrettyJSONRedirectedFile verifies that redirected files
// contain valid, indented JSON without terminal escape sequences.
func TestPrettyJSONRedirectedFile(t *testing.T) {
	configureJSONTerminal(t)

	file, err := os.CreateTemp(t.TempDir(), "report-*.json")
	if err != nil {
		t.Fatal(err)
	}

	result, renderErr := renderRedirectedJSON(file)

	closeErr := file.Close()

	if renderErr != nil {
		t.Fatalf("render redirected JSON: %v", renderErr)
	}

	if closeErr != nil {
		t.Fatalf("close JSON file: %v", closeErr)
	}

	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("read JSON file: %v", err)
	}

	assertRedirectedJSON(t, data, result)
}

// TestPrettyJSONRedirectedPipe verifies that piped output
// remains valid JSON suitable for downstream consumers.
func TestPrettyJSONRedirectedPipe(t *testing.T) {
	configureJSONTerminal(t)

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer reader.Close()

	type readResult struct {
		data []byte
		err  error
	}

	done := make(chan readResult, 1)

	go func() {
		data, err := io.ReadAll(reader)
		done <- readResult{
			data: data,
			err:  err,
		}
	}()

	result, renderErr := renderRedirectedJSON(writer)

	closeErr := writer.Close()
	received := <-done

	if renderErr != nil {
		t.Fatalf("render piped JSON: %v", renderErr)
	}

	if closeErr != nil {
		t.Fatalf("close pipe writer: %v", closeErr)
	}

	if received.err != nil {
		t.Fatalf("read piped JSON: %v", received.err)
	}

	assertRedirectedJSON(t, received.data, result)
}

// TestPrettyJSONRedirectedBuffer verifies that in-memory
// consumers receive uncolored, machine-readable JSON.
func TestPrettyJSONRedirectedBuffer(t *testing.T) {
	configureJSONTerminal(t)

	var out bytes.Buffer

	result, err := renderRedirectedJSON(&out)
	if err != nil {
		t.Fatalf("render buffered JSON: %v", err)
	}

	assertRedirectedJSON(t, out.Bytes(), result)
}

// configureJSONTerminal establishes an environment where
// terminal colors would otherwise be permitted.
//
// This prevents CI settings or inherited environment variables
// from masking incorrect destination detection.
func configureJSONTerminal(t *testing.T) {
	t.Helper()

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("CI", "")
}

// renderRedirectedJSON exercises terminal detection and package
// report rendering using the supplied output destination.
func renderRedirectedJSON(out io.Writer) (report, error) {
	opts := options{
		json:   true,
		pretty: true,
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

	ui := detectDisplay(out, os.Stderr, opts)

	err := ui.render(
		out,
		opts,
		result,
		distribution.UpToDate,
		0,
	)

	return result, err
}

// assertRedirectedJSON verifies that redirected output contains
// no ANSI escape bytes and preserves the exact JSON contract.
func assertRedirectedJSON(
	t *testing.T,
	data []byte,
	expected report,
) {
	t.Helper()

	if bytes.IndexByte(data, 0x1b) >= 0 {
		t.Errorf("unexpected ANSI escape byte in JSON: %q", data)
	}

	if !json.Valid(data) {
		t.Fatalf("invalid redirected JSON: %q", data)
	}

	assertJSONFormatting(
		t,
		string(data),
		expected,
		true,
	)
}
