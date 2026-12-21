//go:build !windows

package git

import "testing"

// observeGitProcess provides a no-op observer on platforms
// where Windows process handles are unavailable.
func observeGitProcess(
	t *testing.T,
	_ string,
) func() {
	t.Helper()

	return func() {}
}
