//go:build !linux && !windows

package cli

import "os"

func terminal(file *os.File) (bool, bool) {
	return false, false
}
