// Package git provides repository operations for NomadRelay
// distribution tools.
//
// Git commands are executed through the installed Git executable
// within a configured working directory.
//
// Operations support context cancellation, execution deadlines,
// and structured command errors.
//
// Repository operations expose commit and tree identifiers without
// introducing package distribution policies.
package git
