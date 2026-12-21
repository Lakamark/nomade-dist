package main

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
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
