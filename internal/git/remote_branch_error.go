package git

import (
	"errors"
	"os/exec"
	"strings"
)

// IsMissingRemoteBranch reports whether a Git fetch failed
// because the requested remote branch does not exist.
//
// Git exit code 128 alone is insufficient because transport
// and authentication failures can produce the same code.
//
// FetchBranch enforces the C locale through its isolated
// transport environment.
//
// Cleanup failures must always remain visible to callers.
func IsMissingRemoteBranch(err error, branch string) bool {
	var cleanupError *CleanupError
	if errors.As(err, &cleanupError) {
		return false
	}

	var commandError *CommandError
	if !errors.As(err, &commandError) {
		return false
	}

	if commandError.Command != "fetch" {
		return false
	}

	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 128 {
		return false
	}

	expected := "fatal: couldn't find remote ref refs/heads/" + branch

	return strings.HasPrefix(
		commandError.Err.Error(),
		expected+": exit status 128",
	) || strings.TrimSpace(string(exitError.Stderr)) == expected
}
