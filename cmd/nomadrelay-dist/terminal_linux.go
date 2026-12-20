package main

import (
	"os"
	"syscall"
	"unsafe"
)

func terminal(file *os.File) (bool, bool) {
	var state syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&state)))

	return errno == 0, errno == 0
}
