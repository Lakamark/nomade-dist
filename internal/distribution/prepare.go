package distribution

import "fmt"

// ShouldPrepare permits only an update with a shared, fast-forward history.
// Identical contents require no action, even when the commits differ.
func (s Status) ShouldPrepare() (bool, error) {
	switch s {
	case UpdateAvailable:
		return true, nil
	case UpToDate:
		return false, nil
	default:
		return false, fmt.Errorf("cannot prepare distribution: %s", s)
	}
}
