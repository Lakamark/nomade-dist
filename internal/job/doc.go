// Package job manages external command execution and cancellation.
//
// On Windows, commands start suspended and are assigned to an
// isolated Job Object before execution resumes. This prevents
// the launcher from creating descendants before job assignment.
//
// Cancellation requests termination of job members and waits
// for observed processes using a shared synchronization deadline.
//
// Windows AMD64 uses Process Snapshotting APIs to identify the
// initial thread without enumerating all system threads.
// Other Windows architectures use the Tool Help API.
//
// On non-Windows platforms, command execution delegates to
// the standard os/exec implementation.
//
// Callers must construct commands with exec.CommandContext
// using the same context supplied to Output.
package job
