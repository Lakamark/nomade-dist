package git

import "errors"

var (
	// ErrEmptyRevision indicates that a Git revision was not provided.
	ErrEmptyRevision = errors.New("git revision must not be empty")

	// ErrEmptyPrefix indicates that a subtree prefix was not provided.
	ErrEmptyPrefix = errors.New("subtree prefix must not be empty")

	// ErrShallowRepository indicates that the repository history is incomplete.
	ErrShallowRepository = errors.New("cannot extract a subtree from a shallow repository")

	// ErrSubtreeCacheMismatch indicates that the cached commit tree
	// does not match the requested source subtree.
	ErrSubtreeCacheMismatch = errors.New("cached commit tree does not match source subtree")

	// ErrEmptyRemote indicates that a remote is empty or whitespace-only.
	ErrEmptyRemote = errors.New("git remote must not be empty")

	// ErrEmptyBranch indicates that a branch is empty or whitespace-only.
	ErrEmptyBranch = errors.New("git branch must not be empty")

	// ErrInvalidRemote indicates that a Git remote is invalid.
	ErrInvalidRemote = errors.New("invalid git remote")

	// ErrInvalidBranch indicates that a Git branch name is invalid.
	ErrInvalidBranch = errors.New("invalid git branch name")

	// ErrUnsupportedRemoteProtocol indicates a disallowed Git transport.
	ErrUnsupportedRemoteProtocol = errors.New("unsupported git remote protocol")

	// ErrPublishVerificationFailed indicates that the push completed
	// but the remote state could not be verified.
	ErrPublishVerificationFailed = errors.New(
		"push completed, remote verification failed",
	)

	// ErrPublishUncertain indicates that the push failed or was
	// interrupted and the remote state must be verified before retrying.
	ErrPublishUncertain = errors.New(
		"push failed or interrupted, verify remote before retrying",
	)

	// ErrPublishCleanupFailed indicates that publication succeeded
	// and was verified, but local preparation cleanup failed.
	ErrPublishCleanupFailed = errors.New(
		"published and verified but local cleanup failed",
	)

	// ErrAlreadyPrepared indicates that a matching preparation
	// already exists for the current package and destination.
	ErrAlreadyPrepared = errors.New(
		"package already prepared",
	)
)
