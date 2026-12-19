package config

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestValidateJSONKeysPreservesReaderError(t *testing.T) {
	t.Parallel()

	expected := errors.New("simulated reader failure")

	reader := iotest.ErrReader(expected)

	err := validateJSONKeys(reader)

	if !errors.Is(err, expected) {
		t.Fatalf("expected original reader error, got %v", err)
	}
}

func TestValidateJSONKeysPreservesObjectKeyReadError(t *testing.T) {
	t.Parallel()

	expected := errors.New("simulated object key read failure")

	reader := io.MultiReader(
		strings.NewReader(`{"pack`),
		iotest.ErrReader(expected),
	)

	err := validateJSONKeys(reader)

	if !errors.Is(err, expected) {
		t.Fatalf("expected original reader error, got %v", err)
	}
}
