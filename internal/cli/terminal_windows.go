package cli

import (
	"os"
	"syscall"
)

// terminal determines whether the supplied file refers to a
// Windows console and supports ANSI virtual terminal processing.
//
// Console capabilities are inspected without modifying the
// console mode or taking ownership of the underlying handle.
//
// Files, pipes and unavailable handles are treated as
// non-interactive destinations.
func terminal(file *os.File) (bool, bool) {
	const virtualTerminalProcessing = 0x0004

	if file == nil {
		return false, false
	}

	conn, err := file.SyscallConn()
	if err != nil {
		return false, false
	}

	var mode uint32
	var consoleErr error

	err = conn.Control(func(fd uintptr) {
		consoleErr = syscall.GetConsoleMode(
			syscall.Handle(fd),
			&mode,
		)
	})

	if err != nil || consoleErr != nil {
		return false, false
	}

	return true, mode&virtualTerminalProcessing != 0
}
