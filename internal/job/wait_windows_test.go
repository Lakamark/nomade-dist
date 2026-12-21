package job

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestProcessJobTerminatesAndWaitsForMultipleProcesses verifies
// that cancellation waits for every observed job member to exit.
func TestProcessJobTerminatesAndWaitsForMultipleProcesses(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	job, err := newProcessJob()
	if err != nil {
		t.Fatalf("create process job: %v", err)
	}

	t.Cleanup(func() {
		if err := job.close(); err != nil {
			t.Errorf("close process job: %v", err)
		}
	})

	const processCount = 3

	var commands []*exec.Cmd
	var handles []windows.Handle

	for range processCount {
		cmd := exec.CommandContext(ctx, "git", "--version")

		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: windows.CREATE_SUSPENDED,
		}

		if err := cmd.Start(); err != nil {
			t.Fatalf("start suspended Git process: %v", err)
		}

		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})

		if err := job.assign(cmd.Process.Pid); err != nil {
			t.Fatalf("assign Git process: %v", err)
		}

		handle, err := windows.OpenProcess(
			windows.SYNCHRONIZE,
			false,
			uint32(cmd.Process.Pid),
		)
		if err != nil {
			t.Fatalf("open Git process: %v", err)
		}

		t.Cleanup(func() {
			if err := windows.CloseHandle(handle); err != nil {
				t.Errorf("close process handle: %v", err)
			}
		})

		commands = append(commands, cmd)
		handles = append(handles, handle)
	}

	// Verify that every process belongs to the job.
	pids, err := job.processIDs()
	if err != nil {
		t.Fatalf("query job processes: %v", err)
	}

	if len(pids) != processCount {
		t.Fatalf(
			"expected %d job processes, got %d",
			processCount,
			len(pids),
		)
	}

	for _, cmd := range commands {
		if !slices.Contains(pids, uintptr(cmd.Process.Pid)) {
			t.Fatalf(
				"process %d missing from job",
				cmd.Process.Pid,
			)
		}
	}

	// Termination must synchronize all observed processes.
	if err := job.terminateAndWait(); err != nil {
		t.Fatalf("terminate and wait: %v", err)
	}

	if ctx.Err() != nil {
		t.Fatalf("unexpected context cancellation: %v", ctx.Err())
	}

	// Check immediately, before cmd.Wait can hide a race.
	for i, handle := range handles {
		state, err := windows.WaitForSingleObject(handle, 0)
		if err != nil {
			t.Fatalf("inspect process %d: %v", i, err)
		}

		if state != windows.WAIT_OBJECT_0 {
			t.Errorf(
				"process %d survived job termination",
				commands[i].Process.Pid,
			)
		}
	}

	// Release process resources and verify termination codes.
	for _, cmd := range commands {
		err := cmd.Wait()

		var exitErr *exec.ExitError

		if !errors.As(err, &exitErr) {
			t.Fatalf("expected process exit error, got %v", err)
		}

		if exitErr.ExitCode() != 1 {
			t.Errorf(
				"expected exit code 1, got %d",
				exitErr.ExitCode(),
			)
		}
	}
}

// TestProcessJobTerminatesEmptyJob verifies that cancellation
// remains safe when no processes are associated with the job.
func TestProcessJobTerminatesEmptyJob(t *testing.T) {
	t.Parallel()

	job, err := newProcessJob()
	if err != nil {
		t.Fatalf("create process job: %v", err)
	}

	t.Cleanup(func() {
		if err := job.close(); err != nil {
			t.Errorf("close process job: %v", err)
		}
	})

	pids, err := job.processIDs()
	if err != nil {
		t.Fatalf("query empty process job: %v", err)
	}

	if len(pids) != 0 {
		t.Fatalf("expected empty job, got %d processes", len(pids))
	}

	if err := job.terminateAndWait(); err != nil {
		t.Fatalf("terminate empty job: %v", err)
	}
}

// TestProcessJobWaitRejectsInvalidHandle verifies that native
// synchronization errors remain available to callers.
func TestProcessJobWaitRejectsInvalidHandle(t *testing.T) {
	t.Parallel()

	err := waitForJobProcesses([]windows.Handle{0})

	if !errors.Is(err, windows.ERROR_INVALID_HANDLE) {
		t.Fatalf(
			"expected invalid handle error, got %v",
			err,
		)
	}
}

// TestProcessJobWaitTimesOut verifies that synchronization
// remains bounded when a handle never becomes signaled.
func TestProcessJobWaitTimesOut(t *testing.T) {
	t.Parallel()

	event, err := windows.CreateEvent(
		nil,
		1,
		0,
		nil,
	)
	if err != nil {
		t.Fatalf("create synchronization event: %v", err)
	}

	t.Cleanup(func() {
		if err := windows.CloseHandle(event); err != nil {
			t.Errorf("close synchronization event: %v", err)
		}
	})

	startedAt := time.Now()

	err = waitForJobProcesses([]windows.Handle{event})

	elapsed := time.Since(startedAt)

	if !errors.Is(err, errJobWaitTimeout) {
		t.Fatalf(
			"expected job termination timeout, got %v",
			err,
		)
	}

	if elapsed < jobWaitTimeout-100*time.Millisecond {
		t.Fatalf(
			"synchronization returned prematurely after %s",
			elapsed,
		)
	}
}

// TestProcessJobRejectsClosedJob verifies that a released
// job cannot be inspected or used for cancellation.
func TestProcessJobRejectsClosedJob(t *testing.T) {
	t.Parallel()

	job, err := newProcessJob()
	if err != nil {
		t.Fatalf("create process job: %v", err)
	}

	if err := job.close(); err != nil {
		t.Fatalf("close process job: %v", err)
	}

	t.Run("query processes", func(t *testing.T) {
		pids, err := job.processIDs()

		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("expected closed job error, got %v", err)
		}

		if len(pids) != 0 {
			t.Fatal("closed job returned process identifiers")
		}
	})

	t.Run("terminate", func(t *testing.T) {
		err := job.terminate()

		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("expected closed job error, got %v", err)
		}
	})

	t.Run("terminate and wait", func(t *testing.T) {
		err := job.terminateAndWait()

		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("expected closed job error, got %v", err)
		}
	})

	t.Run("repeated close", func(t *testing.T) {
		if err := job.close(); err != nil {
			t.Fatalf("repeated close failed: %v", err)
		}
	})

	t.Run("assign process", func(t *testing.T) {
		err := job.assign(0)

		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("expected closed job error, got %v", err)
		}
	})
}
