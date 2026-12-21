package git

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// observeGitProcess obtains a synchronization handle for the
// Git process identified by its Trace2 session ID.
//
// The handle remains valid even if Windows subsequently
// reuses the process identifier.
func observeGitProcess(
	t *testing.T,
	sid string,
) func() {
	t.Helper()

	index := strings.LastIndex(sid, "-P")
	if index < 0 {
		t.Fatal("missing process identifier in Git Trace2 session")
	}

	pid, err := strconv.ParseUint(
		sid[index+2:],
		16,
		32,
	)
	if err != nil {
		t.Fatalf("parse Git process identifier: %v", err)
	}

	handle, err := windows.OpenProcess(
		windows.SYNCHRONIZE,
		false,
		uint32(pid),
	)
	if err != nil {
		t.Fatalf("open Git process %d: %v", pid, err)
	}

	t.Cleanup(func() {
		if err := windows.CloseHandle(handle); err != nil {
			t.Errorf("close Git process handle: %v", err)
		}
	})

	// Cancellation must complete before the caller regains
	// control and releases the repository lock.
	return func() {
		t.Helper()

		state, err := windows.WaitForSingleObject(handle, 0)
		if err != nil {
			t.Fatalf("inspect Git process %d: %v", pid, err)
		}

		switch state {
		case windows.WAIT_OBJECT_0:
			return

		case uint32(windows.WAIT_TIMEOUT):
			t.Errorf(
				"Git process %d survived cancellation",
				pid,
			)

		default:
			t.Fatalf("unexpected process state: %d", state)
		}
	}
}

// TestProcessCancellationPreservesCommandErrors verifies that
// cancellation, exit failures and job timeouts remain identifiable.
func TestProcessCancellationPreservesCommandErrors(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	exitErr := &exec.ExitError{}

	cancelErr := errors.New("job process termination timed out")

	err := errors.Join(exitErr, cancelErr)

	commandErr := &CommandError{
		Command: "update-ref",
		Err:     wrapCommandError(ctx, err),
	}

	if !errors.Is(commandErr, context.Canceled) {
		t.Error("context cancellation was lost")
	}

	if !errors.Is(commandErr, cancelErr) {
		t.Error("job termination timeout was lost")
	}

	var preserved *exec.ExitError

	if !errors.As(commandErr, &preserved) {
		t.Fatal("process exit error was lost")
	}

	if preserved != exitErr {
		t.Error("original process exit error was replaced")
	}
}
