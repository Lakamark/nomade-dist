//go:build windows && amd64

package job

import (
	"context"
	"errors"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestProcessSnapshotResumesSuspendedGit verifies that a
// process-specific snapshot identifies the initial Git thread.
func TestProcessSnapshotResumesSuspendedGit(t *testing.T) {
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

	cmd := exec.CommandContext(ctx, "git", "--version")

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("start suspended Git: %v", err)
	}

	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	if err := job.assign(cmd.Process.Pid); err != nil {
		t.Fatalf("assign process: %v", err)
	}

	pid := uint32(cmd.Process.Pid)

	threadID, err := snapshotProcessThread(pid)
	if err != nil {
		t.Fatalf("identify process thread: %v", err)
	}

	t.Logf("Process ID: %d", pid)
	t.Logf("Thread ID: %d", threadID)

	if err := resumeProcessThread(pid, threadID); err != nil {
		t.Fatalf("resume process thread: %v", err)
	}

	if err := cmd.Wait(); err != nil {
		t.Fatalf("execute Git: %v", err)
	}

	if !cmd.ProcessState.Success() {
		t.Fatal("Git execution failed")
	}
}

// BenchmarkWindowsProcessSnapshot measures targeted thread
// discovery without including process creation in the result.
func BenchmarkWindowsProcessSnapshot(b *testing.B) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "--version")

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	if err := cmd.Start(); err != nil {
		b.Fatal(err)
	}

	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	pid := uint32(cmd.Process.Pid)

	b.ReportAllocs()

	for b.Loop() {
		threadID, err := snapshotProcessThread(pid)
		if err != nil {
			b.Fatal(err)
		}

		if threadID == 0 {
			b.Fatal("invalid thread identifier")
		}
	}
}

// TestProcessJobAbortPreservesStartupFailure verifies that
// initialization failures terminate suspended processes and
// preserve the original error for callers.
func TestProcessJobAbortPreservesStartupFailure(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "--version")

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("start suspended process: %v", err)
	}

	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	handle, err := windows.OpenProcess(
		windows.SYNCHRONIZE,
		false,
		uint32(cmd.Process.Pid),
	)
	if err != nil {
		t.Fatalf("open process handle: %v", err)
	}

	t.Cleanup(func() {
		if err := windows.CloseHandle(handle); err != nil {
			t.Errorf("close process handle: %v", err)
		}
	})

	cause := errors.New("simulated initialization failure")

	err = abortProcess(cmd, cause)

	if !errors.Is(err, cause) {
		t.Fatal("original initialization failure was lost")
	}

	if ctx.Err() != nil {
		t.Fatalf("unexpected context cancellation: %v", ctx.Err())
	}

	if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatal("aborted process was not collected")
	}

	state, err := windows.WaitForSingleObject(handle, 0)
	if err != nil {
		t.Fatalf("inspect aborted process: %v", err)
	}

	if state != windows.WAIT_OBJECT_0 {
		t.Fatal("suspended process survived initialization failure")
	}
}
