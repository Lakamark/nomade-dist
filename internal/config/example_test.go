package config_test

import (
	"path/filepath"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
)

func TestExampleConfigurationIsValid(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"nomadrelay-dist.example.json",
	)

	configuration, err := config.Load(path)
	if err != nil {
		t.Fatalf("invalid example configuration: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
	}

	pkg, err := configuration.Package("core")
	if err != nil {
		t.Fatalf("unable to retrieve core package: %v", err)
	}

	if pkg.Prefix() != "packages/core" {
		t.Fatalf("unexpected package prefix: %q", pkg.Prefix())
	}

	if pkg.Remote() != "https://github.com/Lakamark/nomad-relay-core.git" {
		t.Fatalf("unexpected package remote: %q", pkg.Remote())
	}

	if pkg.Branch() != "main" {
		t.Fatalf("unexpected package branch: %q", pkg.Branch())
	}
}
