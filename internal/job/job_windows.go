package job

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processJob owns a Windows Job Object associated with
// a single Git command and its descendant processes.
type processJob struct {
	handle windows.Handle
}

// newProcessJob creates an isolated Windows Job Object.
//
// Closing the last handle terminates any remaining processes
// associated with the job.
func newProcessJob() (*processJob, error) {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf(
			"create process job: %w",
			err,
		)
	}

	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION

	limits.BasicLimitInformation.LimitFlags =
		windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	_, err = windows.SetInformationJobObject(
		handle,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)),
		uint32(unsafe.Sizeof(limits)),
	)
	if err != nil {
		_ = windows.CloseHandle(handle)

		return nil, fmt.Errorf(
			"configure process job: %w",
			err,
		)
	}

	return &processJob{
		handle: handle,
	}, nil
}

// assign attaches a process to the job.
//
// The caller must keep the process suspended until assignment
// succeeds to prevent descendants from escaping the job.
func (j *processJob) assign(pid int) error {
	if j.handle == 0 {
		return os.ErrClosed
	}

	const access = windows.PROCESS_SET_QUOTA |
		windows.PROCESS_TERMINATE

	process, err := windows.OpenProcess(
		access,
		false,
		uint32(pid),
	)
	if err != nil {
		return fmt.Errorf(
			"open process for job assignment: %w",
			err,
		)
	}

	defer windows.CloseHandle(process)

	if err := windows.AssignProcessToJobObject(
		j.handle,
		process,
	); err != nil {
		return fmt.Errorf(
			"assign process to job: %w",
			err,
		)
	}

	return nil
}

// terminate requests termination of every process associated
// with the job and rejects previously released handles.
func (j *processJob) terminate() error {
	if j.handle == 0 {
		return os.ErrClosed
	}

	if err := windows.TerminateJobObject(j.handle, 1); err != nil {
		return fmt.Errorf(
			"terminate process job: %w",
			err,
		)
	}

	return nil
}

// close releases the native job handle.
//
// The owner must ensure that no concurrent operation is using
// the handle before closing it.
func (j *processJob) close() error {
	if j.handle == 0 {
		return nil
	}

	if err := windows.CloseHandle(j.handle); err != nil {
		return fmt.Errorf(
			"close process job: %w",
			err,
		)
	}

	j.handle = 0

	return nil
}
