package job

import (
	"errors"
	"fmt"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	jobProcessIDList = 3
	jobWaitTimeout   = 2 * time.Second
)

// errJobWaitTimeout indicates that at least one process
// did not terminate within the shared waiting deadline.
var errJobWaitTimeout = errors.New(
	"job process termination timed out",
)

// processIDs returns a snapshot of the processes currently
// associated with the Windows job.
func (j *processJob) processIDs() ([]uintptr, error) {
	if j.handle == 0 {
		return nil, os.ErrClosed
	}

	for capacity := 16; capacity <= 65536; capacity *= 2 {
		headerSize := 8 / int(unsafe.Sizeof(uintptr(0)))
		buffer := make([]uintptr, headerSize+capacity)

		err := windows.QueryInformationJobObject(
			j.handle,
			jobProcessIDList,
			uintptr(unsafe.Pointer(&buffer[0])),
			uint32(len(buffer))*uint32(unsafe.Sizeof(uintptr(0))),
			nil,
		)

		if errors.Is(err, windows.ERROR_MORE_DATA) {
			continue
		}

		if err != nil {
			return nil, fmt.Errorf(
				"query job processes: %w",
				err,
			)
		}

		header := (*[2]uint32)(unsafe.Pointer(&buffer[0]))
		count := int(header[1])

		if count < 0 || count > capacity {
			return nil, errors.New(
				"invalid job process count",
			)
		}

		return buffer[headerSize : headerSize+count], nil
	}

	return nil, errors.New("job process list too large")
}

// terminateAndWait requests termination of the job and waits
// for the processes observed before cancellation to exit.
func (j *processJob) terminateAndWait() error {
	if j.handle == 0 {
		return os.ErrClosed
	}

	pids, snapshotErr := j.processIDs()

	handles := make([]windows.Handle, 0, len(pids))

	defer func() {
		for _, handle := range handles {
			_ = windows.CloseHandle(handle)
		}
	}()

	var openErr error

	for _, pid := range pids {
		handle, err := windows.OpenProcess(
			windows.SYNCHRONIZE,
			false,
			uint32(pid),
		)

		// The process may have exited after the snapshot.
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			continue
		}

		if err != nil {
			openErr = errors.Join(
				openErr,
				fmt.Errorf(
					"open job process %d: %w",
					pid,
					err,
				),
			)

			continue
		}

		handles = append(handles, handle)
	}

	// Always request termination, even if inspection failed.
	if err := j.terminate(); err != nil {
		return errors.Join(snapshotErr, openErr, err)
	}

	waitErr := waitForJobProcesses(handles)

	return errors.Join(snapshotErr, openErr, waitErr)
}

// waitForJobProcesses waits for process termination using
// a single deadline shared by all synchronization handles.
func waitForJobProcesses(handles []windows.Handle) error {
	deadline := time.Now().Add(jobWaitTimeout)

	for _, handle := range handles {
		remaining := time.Until(deadline)

		var timeout uint32

		if remaining > 0 {
			timeout = uint32(
				(remaining + time.Millisecond - 1) /
					time.Millisecond,
			)
		}

		state, err := windows.WaitForSingleObject(
			handle,
			timeout,
		)
		if err != nil {
			return fmt.Errorf(
				"wait for job process: %w",
				err,
			)
		}

		switch state {
		case windows.WAIT_OBJECT_0:
			continue

		case uint32(windows.WAIT_TIMEOUT):
			return errJobWaitTimeout

		default:
			return fmt.Errorf(
				"unexpected job process wait state: %d",
				state,
			)
		}
	}

	return nil
}
