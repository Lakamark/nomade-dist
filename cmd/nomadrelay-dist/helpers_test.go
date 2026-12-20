package main

import (
	"bytes"
	"os"
	"testing"
)

// runCLI executes the CLI and captures its output.
func runCLI(args ...string) (exitCode int, stdout string, stderr string) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	exitCode = run(args, &out, &errOut)

	return exitCode, out.String(), errOut.String()
}

// writeConfigurationFile creates a configuration file
// in the current test directory.
func writeConfigurationFile(t *testing.T, content string) {
	t.Helper()

	if err := os.WriteFile(
		"nomadrelay-dist.json",
		[]byte(content),
		0600,
	); err != nil {
		t.Fatalf("unable to create configuration file: %v", err)
	}
}
