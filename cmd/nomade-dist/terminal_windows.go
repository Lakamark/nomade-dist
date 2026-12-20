package main

import (
	"os"
	"syscall"
)

func terminal(file *os.File) (bool, bool) {
	const virtualTerminalProcessing = 0x0004

	var mode uint32
	err := syscall.GetConsoleMode(syscall.Handle(file.Fd()), &mode)

	return err == nil, err == nil && mode&virtualTerminalProcessing != 0
}
