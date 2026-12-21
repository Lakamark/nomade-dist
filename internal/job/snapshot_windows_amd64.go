//go:build windows && amd64

package job

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pssCaptureThreads = 0x00000080
	pssWalkThreads    = 3
)

var (
	snapshotKernel = windows.NewLazySystemDLL("kernel32.dll")

	pssCaptureSnapshot = snapshotKernel.NewProc(
		"PssCaptureSnapshot",
	)

	pssFreeSnapshot = snapshotKernel.NewProc(
		"PssFreeSnapshot",
	)

	pssWalkSnapshot = snapshotKernel.NewProc(
		"PssWalkSnapshot",
	)

	pssWalkMarkerCreate = snapshotKernel.NewProc(
		"PssWalkMarkerCreate",
	)

	pssWalkMarkerFree = snapshotKernel.NewProc(
		"PssWalkMarkerFree",
	)
)

// snapshotThreadEntry represents the native PSS_THREAD_ENTRY
// layout on 64-bit Windows.
type snapshotThreadEntry struct {
	ExitStatus               uint32
	TebBaseAddress           uintptr
	ProcessID                uint32
	ThreadID                 uint32
	AffinityMask             uintptr
	Priority                 int32
	BasePriority             int32
	LastSyscallFirstArgument uintptr
	LastSyscallNumber        uint16
	CreateTime               windows.Filetime
	ExitTime                 windows.Filetime
	KernelTime               windows.Filetime
	UserTime                 windows.Filetime
	Win32StartAddress        uintptr
	CaptureTime              windows.Filetime
	Flags                    uint32
	SuspendCount             uint16
	SizeOfContextRecord      uint16
	ContextRecord            uintptr
}

// snapshotProcessThread identifies the only thread belonging
// to a suspended process using a process-specific snapshot.
func snapshotProcessThread(pid uint32) (id uint32, resultErr error) {
	process, err := windows.OpenProcess(
		windows.PROCESS_QUERY_INFORMATION|
			windows.PROCESS_VM_READ,
		false,
		pid,
	)
	if err != nil {
		return 0, fmt.Errorf("open process: %w", err)
	}

	defer func() {
		if err := windows.CloseHandle(process); err != nil {
			resultErr = errors.Join(
				resultErr,
				fmt.Errorf("close process handle: %w", err),
			)
		}
	}()

	var snapshot windows.Handle

	result, _, _ := pssCaptureSnapshot.Call(
		uintptr(process),
		pssCaptureThreads,
		0,
		uintptr(unsafe.Pointer(&snapshot)),
	)

	if result != 0 {
		return 0, fmt.Errorf(
			"capture process snapshot: %w",
			syscall.Errno(result),
		)
	}

	defer func() {
		code, _, _ := pssFreeSnapshot.Call(
			uintptr(windows.CurrentProcess()),
			uintptr(snapshot),
		)

		if code != 0 {
			resultErr = errors.Join(
				resultErr,
				fmt.Errorf(
					"free process snapshot: %w",
					syscall.Errno(code),
				),
			)
		}
	}()

	var marker windows.Handle

	result, _, _ = pssWalkMarkerCreate.Call(
		0,
		uintptr(unsafe.Pointer(&marker)),
	)

	if result != 0 {
		return 0, fmt.Errorf(
			"create snapshot marker: %w",
			syscall.Errno(result),
		)
	}

	defer func() {
		code, _, _ := pssWalkMarkerFree.Call(
			uintptr(marker),
		)

		if code != 0 {
			resultErr = errors.Join(
				resultErr,
				fmt.Errorf(
					"free snapshot marker: %w",
					syscall.Errno(code),
				),
			)
		}
	}()

	var threadID uint32

	for {
		var entry snapshotThreadEntry

		result, _, _ = pssWalkSnapshot.Call(
			uintptr(snapshot),
			pssWalkThreads,
			uintptr(marker),
			uintptr(unsafe.Pointer(&entry)),
			unsafe.Sizeof(entry),
		)

		if result == uintptr(windows.ERROR_NO_MORE_ITEMS) {
			break
		}

		if result != 0 {
			return 0, fmt.Errorf(
				"walk process snapshot: %w",
				syscall.Errno(result),
			)
		}

		if entry.ProcessID != pid {
			return 0, fmt.Errorf("unexpected thread owner")
		}

		if threadID != 0 {
			return 0, fmt.Errorf("multiple process threads found")
		}

		threadID = entry.ThreadID
	}

	if threadID == 0 {
		return 0, fmt.Errorf("process thread not found")
	}

	return threadID, nil
}

// resumeSuspendedProcess identifies and resumes the initial
// thread using a process-specific Windows snapshot.
//
// The process must already belong to its Job Object.
func resumeSuspendedProcess(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid suspended process identifier")
	}

	threadID, err := snapshotProcessThread(uint32(pid))
	if err != nil {
		return fmt.Errorf("identify suspended process thread: %w", err)
	}

	return resumeProcessThread(uint32(pid), threadID)
}
