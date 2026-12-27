package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestReadConsentPreservesReadErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "canceled read",
			err:  context.Canceled,
		},
		{
			name: "deadline exceeded",
			err:  context.DeadlineExceeded,
		},
		{
			name: "unexpected input failure",
			err:  errors.New("input read failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := iotest.ErrReader(tt.err)

			err := readConsent(context.Background(), reader)

			if !errors.Is(err, tt.err) {
				t.Fatalf("expected %v, got %v", tt.err, err)
			}
		})
	}
}

func TestReadConsentPreservesEOF(t *testing.T) {
	t.Parallel()

	reader := iotest.ErrReader(io.EOF)

	err := readConsent(context.Background(), reader)

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestConsentEOFDetectsDelayedCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		time.AfterFunc(time.Millisecond, cancel)

		err := resolveConsentEOF(ctx)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context cancellation, got %v", err)
		}
	})
}

func TestConsentEOFWithoutCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		err := resolveConsentEOF(ctx)

		if err == nil || err.Error() != "publication canceled" {
			t.Fatalf("expected declined publication, got %v", err)
		}
	})
}

// TestConfirmPushPropagatesWriteFailure verifies that a failed
// confirmation prompt prevents consent from being requested.
func TestConfirmPushPropagatesWriteFailure(t *testing.T) {
	t.Parallel()

	writeErr := errors.New("unable to display confirmation")

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "https://example.com/distribution.git",
		Branch: "main",
		Commit: "abcdef1234567890",
	}

	err := confirmPush(
		context.Background(),
		failingOutputWriter{err: writeErr},
		snapshot,
		"1234567890abcdef",
	)

	if !errors.Is(err, writeErr) {
		t.Fatalf(
			"expected confirmation write error %v, got %v",
			writeErr,
			err,
		)
	}
}

// TestReadConsentRejectsUnconfirmedResponses verifies that
// publication requires explicit lowercase confirmation.
func TestReadConsentRejectsUnconfirmedResponses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "explicit refusal", input: "no\n"},
		{name: "empty response", input: "\n"},
		{name: "whitespace only", input: "   \n"},
		{name: "abbreviated confirmation", input: "y\n"},
		{name: "uppercase confirmation", input: "YES\n"},
		{name: "mixed case confirmation", input: "Yes\n"},
		{name: "additional text", input: "yes please\n"},
		{name: "multiple responses", input: "no\nyes\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := readConsent(
				context.Background(),
				strings.NewReader(tt.input),
			)

			if err == nil {
				t.Fatal("expected publication rejection")
			}

			const want = "publication canceled"

			if err.Error() != want {
				t.Fatalf(
					"expected %q, got %q",
					want,
					err,
				)
			}
		})
	}
}

// TestReadConsentAcceptsExplicitConfirmation verifies that
// explicit consent is recognized across supported line endings
// and surrounding whitespace.
func TestReadConsentAcceptsExplicitConfirmation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "Linux line ending", input: "yes\n"},
		{name: "Windows line ending", input: "yes\r\n"},
		{name: "leading spaces", input: "  yes\n"},
		{name: "trailing spaces", input: "yes  \n"},
		{name: "surrounding spaces", input: "  yes  \n"},
		{name: "surrounding tabs", input: "\tyes\t\n"},
		{name: "first response accepted", input: "yes\nno\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := readConsent(
				context.Background(),
				strings.NewReader(tt.input),
			)

			if err != nil {
				t.Fatalf(
					"expected explicit confirmation, got %v",
					err,
				)
			}
		})
	}
}

// TestReadConsentCancelsPendingInput verifies that cancellation
// interrupts an incomplete confirmation.
//
// A partial response must never authorize publication.
func TestReadConsentCancelsPendingInput(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	result := make(chan error, 1)

	go func() {
		result <- readConsent(ctx, reader)
	}()

	// Supply a partial confirmation without a line ending.
	// The pipe blocks until the reader consumes the input.
	if _, err := io.WriteString(writer, "yes"); err != nil {
		t.Fatalf("write partial confirmation: %v", err)
	}

	// Simulate an interrupt before the user presses Enter.
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf(
				"expected context cancellation, got %v",
				err,
			)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("consent reader did not respond to cancellation")
	}
}

// TestConfirmPushProtectsRemoteCredentials verifies that
// confirmation prompts omit credentials and sensitive URL data.
func TestConfirmPushProtectsRemoteCredentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
		want   string
	}{
		{
			name:   "HTTPS credentials",
			remote: "https://private-user:private-password@example.com/core.git",
			want:   "example.com/core.git",
		},
		{
			name:   "HTTPS query parameters",
			remote: "https://example.com/core.git?token=private-token",
			want:   "example.com/core.git",
		},
		{
			name:   "HTTPS fragment",
			remote: "https://example.com/core.git#private-fragment",
			want:   "example.com/core.git",
		},
		{
			name:   "SSH credentials",
			remote: "ssh://private-user@example.com/core.git",
			want:   "example.com/core.git",
		},
		{
			name:   "SCP-like remote",
			remote: "private-user@example.com:core.git",
			want:   "configured repository (see nomade-dist.json)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var output bytes.Buffer

			writeErr := errors.New("stop before reading consent")

			// Capture the prompt and prevent interactive input.
			writer := io.MultiWriter(
				&output,
				failingOutputWriter{err: writeErr},
			)

			snapshot := git.Preparation{
				Name:   "core",
				Prefix: "packages/core",
				Remote: tt.remote,
				Branch: "main",
				Commit: "abcdef1234567890",
			}

			err := confirmPush(
				context.Background(),
				writer,
				snapshot,
				"1234567890abcdef",
			)

			if !errors.Is(err, writeErr) {
				t.Fatalf("unexpected confirmation error: %v", err)
			}

			prompt := output.String()

			if strings.Contains(prompt, "private-") {
				t.Fatal("sensitive remote information exposed")
			}

			if !strings.Contains(prompt, tt.want) {
				t.Error("expected a safe destination label")
			}

			if !strings.Contains(prompt, "Type yes to publish:") {
				t.Error("missing explicit confirmation prompt")
			}
		})
	}
}

// TestReadPublicationConsentDetectsDelayedWindowsInterrupt verifies
// that a console EOF preceding Ctrl+C preserves the interruption.
func TestReadPublicationConsentDetectsDelayedWindowsInterrupt(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows console behavior")
	}

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		time.AfterFunc(time.Millisecond, cancel)

		reader := iotest.ErrReader(io.EOF)

		err := readPublicationConsent(ctx, reader)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context cancellation, got %v", err)
		}
	})
}
