package job

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestProcessJobLifecycle verifies native job creation,
// termination and resource cleanup.
func TestProcessJobLifecycle(t *testing.T) {
	t.Parallel()

	job, err := newProcessJob()
	if err != nil {
		t.Fatalf("create process job: %v", err)
	}

	t.Cleanup(func() {
		if err := job.close(); err != nil {
			t.Errorf("cleanup process job: %v", err)
		}
	})

	if job.handle == 0 {
		t.Fatal("expected a valid job handle")
	}

	if err := job.terminate(); err != nil {
		t.Fatalf("terminate empty process job: %v", err)
	}

	if err := job.close(); err != nil {
		t.Fatalf("close process job: %v", err)
	}

	if job.handle != 0 {
		t.Fatal("expected job handle to be released")
	}

	// Repeated cleanup must remain safe.
	if err := job.close(); err != nil {
		t.Fatalf("close process job twice: %v", err)
	}
}

// TestProcessJobRejectsInvalidProcess verifies that an invalid
// process identifier cannot be attached to the job.
func TestProcessJobRejectsInvalidProcess(t *testing.T) {
	t.Parallel()

	job, err := newProcessJob()
	if err != nil {
		t.Fatalf("create process job: %v", err)
	}

	t.Cleanup(func() {
		if err := job.close(); err != nil {
			t.Errorf("cleanup process job: %v", err)
		}
	})

	if err := job.assign(0); err == nil {
		t.Fatal("expected invalid process assignment to fail")
	}
}

// TestProcessJobTerminatesAssignedProcess verifies that a
// suspended Git process can be assigned to a Windows Job Object
// and terminated through that job.
func TestProcessJobTerminatesAssignedProcess(t *testing.T) {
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

	// Create Git without allowing its primary thread to run.
	cmd := exec.CommandContext(ctx, "git", "--version")

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("start suspended Git process: %v", err)
	}

	// Ensure startup failures cannot leave a suspended process.
	waited := false

	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	// Attach the process before allowing any execution.
	if err := job.assign(cmd.Process.Pid); err != nil {
		t.Fatalf("assign Git process to job: %v", err)
	}

	// Terminate the process through the job object.
	if err := job.terminate(); err != nil {
		t.Fatalf("terminate process job: %v", err)
	}

	err = cmd.Wait()
	waited = true

	// The safety timeout must not be responsible for termination.
	if ctx.Err() != nil {
		t.Fatalf("process termination timed out: %v", ctx.Err())
	}

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) {
		t.Fatalf("expected process exit error, got %v", err)
	}

	// processJob.terminate uses exit code 1.
	if exitErr.ExitCode() != 1 {
		t.Fatalf(
			"expected exit code 1, got %d",
			exitErr.ExitCode(),
		)
	}

	if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatal("assigned Git process is still running")
	}
}

// TestProcessJobResumesAssignedProcess verifies that a suspended
// Git process can execute normally after job assignment.
func TestProcessJobResumesAssignedProcess(t *testing.T) {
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

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, "git", "--version")

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("start suspended Git process: %v", err)
	}

	waited := false

	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	if err := job.assign(cmd.Process.Pid); err != nil {
		t.Fatalf("assign Git process: %v", err)
	}

	// Allow execution only after successful job assignment.
	if err := resumeSuspendedProcess(cmd.Process.Pid); err != nil {
		t.Fatalf("resume Git process: %v", err)
	}

	err = cmd.Wait()
	waited = true

	if ctx.Err() != nil {
		t.Fatalf("Git execution timed out: %v", ctx.Err())
	}

	if err != nil {
		t.Fatalf("Git execution failed: %v", err)
	}

	if !strings.HasPrefix(stdout.String(), "git version ") {
		t.Fatalf("unexpected Git output: %q", stdout.String())
	}

	if stderr.Len() != 0 {
		t.Errorf("unexpected Git diagnostic: %q", stderr.String())
	}

	if !cmd.ProcessState.Success() {
		t.Fatal("Git process did not complete successfully")
	}
}
