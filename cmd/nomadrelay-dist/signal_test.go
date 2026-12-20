package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunWithSignalsPropagatesCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	stopped := false

	stop := func() {
		stopped = true
	}

	exitCode := runWithSignals(
		ctx,
		stop,
		t.TempDir(),
		[]string{"status", "core"},
		&stdout,
		&stderr,
	)

	if exitCode != 130 {
		t.Fatalf("expected exit code 130, got %d", exitCode)
	}

	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}

	if !strings.Contains(stderr.String(), "interrupted") {
		t.Fatalf("expected interruption message, got %q", stderr.String())
	}

	if !stopped {
		t.Fatal("expected signal resources to be released")
	}
}

func TestRunWithSignalsAlwaysReleasesResources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		exitCode int
	}{
		{
			name:     "successful help",
			args:     []string{"--help"},
			exitCode: 0,
		},
		{
			name:     "invalid arguments",
			args:     []string{"unknown", "core"},
			exitCode: 2,
		},
		{
			name:     "missing configuration",
			args:     []string{"status", "core"},
			exitCode: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stdout bytes.Buffer
			var stderr bytes.Buffer

			stopCalls := 0

			stop := func() {
				stopCalls++
			}

			exitCode := runWithSignals(
				context.Background(),
				stop,
				t.TempDir(),
				tt.args,
				&stdout,
				&stderr,
			)

			if exitCode != tt.exitCode {
				t.Fatalf(
					"expected exit code %d, got %d",
					tt.exitCode,
					exitCode,
				)
			}

			if stopCalls != 1 {
				t.Fatalf("expected one stop call, got %d", stopCalls)
			}
		})
	}
}
