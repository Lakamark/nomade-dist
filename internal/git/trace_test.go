package git

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// gitTraceEvent represents the relevant fields of a Git Trace2 event.
type gitTraceEvent struct {
	Event string   `json:"event"`
	SID   string   `json:"sid"`
	Argv  []string `json:"argv"`
}

// readGitTraceCommands returns top-level Git commands from a Trace2 file.
func readGitTraceCommands(
	t testing.TB,
	path string,
) [][]string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("unable to open Git trace: %v", err)
	}
	defer file.Close()

	var commands [][]string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		var event gitTraceEvent

		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			t.Fatalf("unable to decode Git trace event: %v", err)
		}

		if event.Event != "start" || strings.Contains(event.SID, "/") {
			continue
		}

		commands = append(commands, event.Argv)
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("unable to read Git trace: %v", err)
	}

	return commands
}
