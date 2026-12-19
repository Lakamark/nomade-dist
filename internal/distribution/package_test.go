package distribution_test

import (
	"errors"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

func TestNewPackageCreatesValidPackage(t *testing.T) {
	t.Parallel()

	const (
		prefix = "packages/core"
		remote = "https://github.com/Lakamark/nomad-relay-core.git"
		branch = "main"
	)

	pkg, err := distribution.NewPackage(prefix, remote, branch)
	if err != nil {
		t.Fatalf("unexpected package creation error: %v", err)
	}

	if pkg.Prefix() != prefix {
		t.Fatalf("expected prefix %q, got %q", prefix, pkg.Prefix())
	}

	if pkg.Remote() != remote {
		t.Fatalf("expected remote %q, got %q", remote, pkg.Remote())
	}

	if pkg.Branch() != branch {
		t.Fatalf("expected branch %q, got %q", branch, pkg.Branch())
	}
}

func TestNewPackageRejectsEmptyProperties(t *testing.T) {
	t.Parallel()

	const (
		prefix = "packages/core"
		remote = "https://github.com/Lakamark/nomad-relay-core.git"
		branch = "main"
	)

	properties := []struct {
		name string
		err  error
	}{
		{name: "prefix", err: distribution.ErrEmptyPackagePrefix},
		{name: "remote", err: distribution.ErrEmptyPackageRemote},
		{name: "branch", err: distribution.ErrEmptyPackageBranch},
	}

	values := []struct {
		name  string
		value string
	}{
		{name: "empty string", value: ""},
		{name: "spaces only", value: "   "},
		{name: "tabs only", value: "\t\t"},
		{name: "mixed whitespace", value: " \t\n\r "},
	}

	for _, property := range properties {
		t.Run(property.name, func(t *testing.T) {
			t.Parallel()

			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					t.Parallel()

					p, r, b := prefix, remote, branch

					switch property.name {
					case "prefix":
						p = value.value
					case "remote":
						r = value.value
					case "branch":
						b = value.value
					}

					pkg, err := distribution.NewPackage(p, r, b)

					if !errors.Is(err, property.err) {
						t.Fatalf("expected %v, got %v", property.err, err)
					}

					if pkg != (distribution.Package{}) {
						t.Fatalf("expected zero-value package, got %+v", pkg)
					}
				})
			}
		})
	}
}
