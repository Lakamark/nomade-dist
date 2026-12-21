package main

import (
	"context"
	"strings"
	"testing"
)

func TestPrepareProtectsReferenceDiagnostics(t *testing.T) {
	isolatePublicationEnvironment(t)

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial commit")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()

	ctx := context.Background()

	const marker = "dt27-private-marker"
	const metadataRef = "refs/nomadrelay/preparation-meta/core"
	const conflictingRef = metadataRef + "/" + marker

	head, err := f.repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve HEAD: %v", err)
	}

	_, err = f.repository.Run(
		ctx,
		"update-ref",
		conflictingRef,
		head,
	)
	if err != nil {
		t.Fatalf("create conflicting reference: %v", err)
	}

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "plain output",
			args: []string{"prepare", "core", "--plain"},
		},
		{
			name: "JSON output",
			args: []string{"prepare", "core", "--json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(
				f.directory,
				tt.args...,
			)

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			if stdout != "" {
				t.Error("expected empty stdout")
			}

			if strings.Contains(stderr, marker) {
				t.Error("sensitive preparation diagnostic exposed")
			}

			if !strings.Contains(stderr, `prepare package "core"`) {
				t.Error("expected package preparation diagnostic")
			}

			refs, err := f.repository.Run(
				ctx,
				"for-each-ref",
				"--format=%(refname)",
				preparedCore,
			)
			if err != nil {
				t.Fatalf("inspect prepared references: %v", err)
			}

			if refs != "" {
				t.Error("unexpected partial preparation")
			}

			actual, err := f.repository.Run(
				ctx,
				"show-ref",
				"--verify",
				"--hash",
				conflictingRef,
			)
			if err != nil {
				t.Fatalf("read conflicting reference: %v", err)
			}

			if actual != head {
				t.Error("conflicting reference was modified")
			}
		})
	}
}
