package job

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// Output executes a command inside an isolated Windows job
// and returns its standard output.
//
// The command starts suspended to ensure job assignment
// completes before descendant processes can be created.
//
// The caller must construct cmd with exec.CommandContext
// using ctx and leave stdout and stderr unset.
func Output(
	ctx context.Context,
	cmd *exec.Cmd,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	job, err := newProcessJob()
	if err != nil {
		return nil, err
	}

	defer job.close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED,
	}

	ready := make(chan struct{})
	cancellationErrors := make(chan error, 1)

	var assigned bool

	// Preserve cancellation failures independently of the
	// process exit status returned by exec.Cmd.Wait.
	cmd.Cancel = func() error {
		<-ready

		if !assigned {
			return cmd.Process.Kill()
		}

		cancelErr := job.terminateAndWait()

		if cancelErr != nil {
			cancellationErrors <- cancelErr
		}

		return cancelErr
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	// Attach the suspended process before allowing execution.
	if err := job.assign(cmd.Process.Pid); err != nil {
		close(ready)

		return nil, abortProcess(cmd, err)
	}

	assigned = true

	// Avoid starting Git if cancellation occurred during setup.
	if err := ctx.Err(); err != nil {
		close(ready)

		return nil, abortProcess(cmd, err)
	}

	if err := resumeSuspendedProcess(cmd.Process.Pid); err != nil {
		close(ready)

		return nil, abortProcess(cmd, err)
	}

	close(ready)

	err = preserveCancellationError(
		cmd.Wait(),
		cancellationErrors,
	)

	// Preserve stderr for the existing Git error wrapping logic.
	var exitErr *exec.ExitError

	if errors.As(err, &exitErr) {
		exitErr.Stderr = stderr.Bytes()
	}

	return stdout.Bytes(), err
}

// abortProcess releases a process that could not complete
// initialization and preserves the original startup failure.
func abortProcess(
	cmd *exec.Cmd,
	cause error,
) error {
	_ = cmd.Process.Kill()
	_ = cmd.Wait()

	return fmt.Errorf("initialize process: %w", cause)
}

// preserveCancellationError retains cancellation failures
// that exec.Cmd.Wait may discard in favor of an exit error.
//
// The caller must invoke this function after cmd.Wait returns.
func preserveCancellationError(
	waitErr error,
	cancellationErrors <-chan error,
) error {
	select {
	case cancelErr := <-cancellationErrors:
		if cancelErr == nil || errors.Is(waitErr, cancelErr) {
			return waitErr
		}

		if waitErr == nil {
			return cancelErr
		}

		return errors.Join(waitErr, cancelErr)

	default:
		return waitErr
	}
}
