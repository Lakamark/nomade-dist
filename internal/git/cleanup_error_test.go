package git

import (
	"errors"
	"testing"
)

func TestCleanupErrorPreservesUnderlyingError(t *testing.T) {
	t.Parallel()

	original := errors.New("unable to remove temporary reference")

	err := &CleanupError{
		Err: original,
	}

	if !errors.Is(err, original) {
		t.Fatal("expected underlying cleanup error to be preserved")
	}

	const expected = "cleanup failed: unable to remove temporary reference"

	if err.Error() != expected {
		t.Fatalf("expected %q, got %q", expected, err.Error())
	}
}

func TestCleanupErrorPreservesCommandError(t *testing.T) {
	t.Parallel()

	original := errors.New("unable to delete reference")

	commandErr := &CommandError{
		Command: "update-ref",
		Err:     original,
	}

	err := &CleanupError{
		Err: commandErr,
	}

	var recovered *CommandError

	if !errors.As(err, &recovered) {
		t.Fatal("expected underlying CommandError")
	}

	if recovered != commandErr {
		t.Fatal("expected original CommandError instance")
	}

	if !errors.Is(err, original) {
		t.Fatal("expected original underlying error")
	}
}
