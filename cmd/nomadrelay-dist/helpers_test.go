package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

// runCLI executes the CLI in the specified working directory
// and captures its output.
func runCLI(
	directory string,
	args ...string,
) (exitCode int, stdout string, stderr string) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	exitCode = run(
		context.Background(),
		directory,
		args,
		&out,
		&errOut,
	)

	return exitCode, out.String(), errOut.String()
}

// writeConfigurationFile creates a configuration file
// in the specified test directory.
func writeConfigurationFile(
	t *testing.T,
	directory string,
	content string,
) {
	t.Helper()

	path := filepath.Join(directory, "nomadrelay-dist.json")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("unable to create configuration file: %v", err)
	}
}
