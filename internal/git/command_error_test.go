package git

import (
	"errors"
	"testing"
)

func TestCommandErrorPreservesOriginalError(t *testing.T) {
	t.Parallel()

	original := errors.New("original error")

	commandError := &CommandError{
		Command: "fetch",
		Err:     original,
	}

	if !errors.Is(commandError, original) {
		t.Error("expected the original error to be preserved")
	}
}

func TestCommandErrorIncludesCommandAndCause(t *testing.T) {
	t.Parallel()

	commandError := &CommandError{
		Command: "fetch",
		Err:     errors.New("connection refused"),
	}

	expected := "git fetch failed: connection refused"

	if commandError.Error() != expected {
		t.Errorf("expected %q, got %q", expected, commandError.Error())
	}
}
