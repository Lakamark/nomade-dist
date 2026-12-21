//go:build !windows

package job

import (
	"context"
	"os/exec"
)

// Output runs Git using the standard Go process
// execution and cancellation behavior.
func Output(
	_ context.Context,
	cmd *exec.Cmd,
) ([]byte, error) {
	return cmd.Output()
}
