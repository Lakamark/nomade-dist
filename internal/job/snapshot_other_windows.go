//go:build windows && !amd64

package job

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// resumeSuspendedProcess resumes the initial thread of a process
// created with CREATE_SUSPENDED.
//
// The caller must assign the process to its job before resuming it.
func resumeSuspendedProcess(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid suspended process identifier")
	}

	snapshot, err := windows.CreateToolhelp32Snapshot(
		windows.TH32CS_SNAPTHREAD,
		0,
	)
	if err != nil {
		return fmt.Errorf("create thread snapshot: %w", err)
	}

	defer windows.CloseHandle(snapshot)

	var entry windows.ThreadEntry32

	entry.Size = uint32(unsafe.Sizeof(entry))

	err = windows.Thread32First(snapshot, &entry)

	var threadID uint32

	for err == nil {
		if entry.OwnerProcessID == uint32(pid) {
			if threadID != 0 {
				return fmt.Errorf(
					"multiple threads found in suspended process",
				)
			}

			threadID = entry.ThreadID
		}

		entry.Size = uint32(unsafe.Sizeof(entry))

		err = windows.Thread32Next(snapshot, &entry)
	}

	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return fmt.Errorf("enumerate process threads: %w", err)
	}

	if threadID == 0 {
		return fmt.Errorf("suspended process thread not found")
	}

	return resumeProcessThread(uint32(pid), threadID)
}
