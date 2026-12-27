package distribution

// Status represents the synchronization state of a package distribution.
type Status uint8

const (
	// Unknown represents an undetermined synchronization state.
	Unknown Status = iota

	// UpToDate indicates that both histories share identical contents.
	UpToDate

	// UpdateAvailable indicates that the distribution is behind.
	UpdateAvailable

	// DistributionAhead indicates that the distribution is ahead.
	DistributionAhead

	// Diverged indicates that both histories evolved independently
	// from a common ancestor.
	Diverged

	// Unrelated indicates that both histories have no common ancestor.
	Unrelated

	// NotInitialized indicates that the remote repository
	// advertises no references and awaits its first distribution.
	NotInitialized
)

// String returns the human-readable synchronization status.
func (s Status) String() string {
	switch s {
	case UpToDate:
		return "up to date"
	case UpdateAvailable:
		return "update available"
	case DistributionAhead:
		return "distribution ahead"
	case Diverged:
		return "diverged histories"
	case Unrelated:
		return "unrelated histories"
	case NotInitialized:
		return "not initialized"
	default:
		return "unknown"
	}
}
