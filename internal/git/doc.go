// Package git provides repository operations for NomadeDist.
//
// Git commands run through the installed Git executable
// within a configured working directory.
//
// Operations support context cancellation, execution deadlines,
// structured command errors and platform-specific process
// management through the internal job package.
//
// The package provides revision resolution, subtree extraction,
// persistent caching, remote inspection, local preparation
// management and verified publication.
//
// Distribution workflow decisions are coordinated by the
// internal workflow package.
package git
