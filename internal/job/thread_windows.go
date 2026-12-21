package job

import (
	"fmt"

	"golang.org/x/sys/windows"
)

var getProcessIDOfThread = windows.
	NewLazySystemDLL("kernel32.dll").
	NewProc("GetProcessIdOfThread")

// resumeProcessThread verifies thread ownership before resuming
// execution to guard against thread identifier reuse.
func resumeProcessThread(pid, threadID uint32) error {
	const access = windows.THREAD_SUSPEND_RESUME |
		windows.THREAD_QUERY_LIMITED_INFORMATION

	thread, err := windows.OpenThread(
		access,
		false,
		threadID,
	)
	if err != nil {
		return fmt.Errorf("open suspended thread: %w", err)
	}

	defer windows.CloseHandle(thread)

	owner, _, callErr := getProcessIDOfThread.Call(
		uintptr(thread),
	)

	if owner == 0 {
		return fmt.Errorf("resolve thread owner: %w", callErr)
	}

	if uint32(owner) != pid {
		return fmt.Errorf("suspended thread owner changed")
	}

	previous, err := windows.ResumeThread(thread)
	if err != nil {
		return fmt.Errorf("resume process thread: %w", err)
	}

	if previous != 1 {
		return fmt.Errorf(
			"unexpected thread suspension count: %d",
			previous,
		)
	}

	return nil
}
