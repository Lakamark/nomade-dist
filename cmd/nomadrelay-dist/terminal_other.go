//go:build !linux && !windows

package main

import "os"

func terminal(file *os.File) (bool, bool) {
	return false, false
}
