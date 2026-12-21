package main

import (
	"os"

	"github.com/Lakamark/nomade-dist/internal/cli"
)

// main delegates command execution to the CLI package.
func main() {
	os.Exit(cli.Main())
}
