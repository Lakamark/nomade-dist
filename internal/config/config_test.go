package config_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

const validConfigurationJSON = `{
	"packages": {
		"core": {
			"prefix": "packages/core",
			"remote": "https://github.com/Lakamark/nomad-relay-core.git",
			"branch": "main"
		}
	}
}`

func TestConfigPackageReturnsConfiguredPackage(t *testing.T) {
	t.Parallel()

	configuration, err := config.Decode(strings.NewReader(validConfigurationJSON))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	pkg, err := configuration.Package("core")
	if err != nil {
		t.Fatalf("unexpected package lookup error: %v", err)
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

func TestConfigPackageRejectsUnknownPackage(t *testing.T) {
	t.Parallel()

	configuration, err := config.Decode(strings.NewReader(validConfigurationJSON))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	pkg, err := configuration.Package("unknown")

	if !errors.Is(err, config.ErrPackageNotFound) {
		t.Fatalf("expected ErrPackageNotFound, got %v", err)
	}

	if pkg != (distribution.Package{}) {
		t.Fatalf("expected zero-value package, got %+v", pkg)
	}
}
