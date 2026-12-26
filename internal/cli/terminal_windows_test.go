package cli

import (
	"os"
	"testing"
)

// TestTerminalWindowsNilFile verifies that a missing file
// safely disables terminal capabilities.
func TestTerminalWindowsNilFile(t *testing.T) {
	t.Parallel()

	interactive, ansi := terminal(nil)

	if interactive || ansi {
		t.Fatalf(
			"unexpected nil file capabilities: interactive=%t ansi=%t",
			interactive,
			ansi,
		)
	}
}

// TestTerminalWindowsClosedFile verifies that unavailable
// handles are treated as non-interactive destinations.
func TestTerminalWindowsClosedFile(t *testing.T) {
	t.Parallel()

	file, err := os.CreateTemp(t.TempDir(), "closed-*.txt")
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	interactive, ansi := terminal(file)

	if interactive || ansi {
		t.Fatalf(
			"unexpected closed file capabilities: interactive=%t ansi=%t",
			interactive,
			ansi,
		)
	}
}

// TestTerminalWindowsRegularFile verifies that inspecting
// a regular file does not prevent subsequent writes.
func TestTerminalWindowsRegularFile(t *testing.T) {
	t.Parallel()

	file, err := os.CreateTemp(t.TempDir(), "terminal-*.txt")
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	interactive, ansi := terminal(file)

	if interactive || ansi {
		t.Fatalf(
			"unexpected file capabilities: interactive=%t ansi=%t",
			interactive,
			ansi,
		)
	}

	if _, err := file.WriteString("NomadeDist"); err != nil {
		t.Fatalf("write after terminal detection: %v", err)
	}
}

// TestTerminalWindowsPipe verifies that both ends of a pipe
// are recognized as non-interactive and remain usable.
func TestTerminalWindowsPipe(t *testing.T) {
	t.Parallel()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer reader.Close()
	defer writer.Close()

	for _, file := range []*os.File{reader, writer} {
		interactive, ansi := terminal(file)

		if interactive || ansi {
			t.Fatalf(
				"unexpected pipe capabilities: interactive=%t ansi=%t",
				interactive,
				ansi,
			)
		}
	}

	if _, err := writer.Write([]byte{'X'}); err != nil {
		t.Fatalf("write after terminal detection: %v", err)
	}

	var data [1]byte

	n, err := reader.Read(data[:])
	if err != nil {
		t.Fatalf("read after terminal detection: %v", err)
	}

	if n != 1 || data[0] != 'X' {
		t.Fatalf("unexpected pipe data: %q", data[:n])
	}
}
