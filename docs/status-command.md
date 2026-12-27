# Distribution status command

The `status` command determines whether a package extracted
from a monorepo is synchronized with its distribution repository.

It combines package configuration, cached subtree extraction
and remote distribution inspection.

The command reports the synchronization status without
publishing changes.

## Usage

```sh
nomade-dist status [--plain | --json] [--no-color] [--verbose] <package>
nomade-dist status --all [--plain | --json] [--no-color] [--verbose]
```

The package argument must identify an entry in the configuration
file located in the current working directory.

Example:

```sh
nomade-dist status core
```

Example plain output:

```text
core: up to date
```

## Requirements

- Git available on the system PATH.
- Git subtree support.
- A local repository with complete history.
- A valid `nomade-dist.json` configuration file.
- A source directory available in the current HEAD revision.
- Access to the configured distribution repository and branch.

Remote access remains subject to Git transport restrictions
and authentication requirements.

See [Git transport policy](git-transport.md).

## Configuration

The command loads `nomade-dist.json` from the current
working directory.

Run the executable from the monorepo root.

```json
{
  "packages": {
    "core": {
      "prefix": "packages/core",
      "remote": "https://github.com/Lakamark/nomad-relay-core.git",
      "branch": "main"
    }
  }
}
```

The selected package provides the following properties.

| Property | Purpose |
|---|---|
| `prefix` | Source directory to extract from the monorepo. |
| `remote` | Distribution repository to inspect. |
| `branch` | Remote distribution branch to fetch. |

The entire configuration is validated before package lookup.

Invalid configuration or an unknown package identifier prevents
subsequent Git operations.

See [Package configuration](package-configuration.md) for
validation rules and the supported document format.

## Execution workflow

The command performs the following operations.

1. Validate command-line arguments.
2. Check whether execution has already been canceled.
3. Load and validate the configuration.
4. Resolve the requested package identifier.
5. Extract the configured prefix from HEAD using the subtree cache.
6. Fetch the configured distribution branch.
7. Compare the extracted and distribution commits.
8. Write the synchronization status to standard output.

Execution stops when an operation fails.

### Workflow diagram

```mermaid
flowchart TD
    A[Validate arguments] --> B[Load configuration]
    B --> C[Find package]
    C --> D[Extract package from HEAD]
    D --> E[Fetch distribution branch]
    E --> F[Compare resolved commits]
    F --> G[Print synchronization status]
    G --> H[Exit with code 0]
```

Invalid arguments, execution failures and cancellation follow
the exit code rules described below.

## Source revision

The command currently extracts the package from `HEAD`.

Uncommitted working tree changes and staged changes are excluded
from the extracted revision.

Commit local package changes before running the command when
those changes must be included in the comparison.

## Synchronization statuses

A successful inspection produces one of six synchronization
statuses.

| Status | Plain output |
|---|---|
| `NotInitialized` | `not initialized` |
| `UpToDate` | `up to date` |
| `UpdateAvailable` | `update available` |
| `DistributionAhead` | `distribution ahead` |
| `Diverged` | `diverged histories` |
| `Unrelated` | `unrelated histories` |

### Not initialized

The configured branch was missing and Git advertised no references.
This is a successful inspection. A missing branch in a repository with
other visible branches or tags is an error. Authentication failures
also remain errors. To preview the first branch, see
[init](commands/README.md#initialize-an-empty-repository).

Single-package JSON keeps `remote_commit` empty and both counters at
zero. No comparison ran. Check `status` before interpreting these values.
The interactive view omits the counters.

### Up to date

```text
core: up to date
```

The extracted and distribution commits are identical, or they
share history and reference identical Git trees.

### Update available

```text
core: update available
```

The extracted package contains changes that are ahead of the
distribution commit.

The distribution commit is an ancestor of the extracted commit,
and their trees differ.

### Distribution ahead

```text
core: distribution ahead
```

The distribution contains changes that are ahead of the
extracted package.

The extracted commit is an ancestor of the distribution commit,
and their trees differ.

### Diverged histories

```text
core: diverged histories
```

Both histories share a common ancestor and have evolved
independently.

Their current trees differ.

### Unrelated histories

```text
core: unrelated histories
```

The extracted package and distribution commits have no
common ancestor.

Independent histories remain unrelated even when their
tracked contents are identical.

See [Distribution comparison](distribution-comparison.md)
for the complete comparison algorithm.

## Output and exit codes

### Interactive terminals

On Windows and Linux, both stdout and stderr must be terminals to
enable interactive output. If either stream is redirected, if `CI`
is nonempty, or if `TERM=dumb`, output defaults to plain text.
Other operating systems currently use plain text by default.

Progress and diagnostics go to stderr. The spinner stops before the
next step or error message. The final report goes to stdout and includes
the source, branch, abbreviated commits, ahead and behind counts and
elapsed time. A cache hit means the stored extraction passed validation.

### Options

Options can appear before or after the package identifier following
`status`. Use `status --help` for the command syntax.

| Option | Behavior |
|---|---|
| `--plain` | Force a single status line without animation or color. |
| `--no-color` | Keep interactive progress and omit ANSI colors. |
| `--verbose` | Add full commit IDs, cache hit and counts to stderr on success. |
| `--json` | Write one JSON object on success without animation or color. |

A nonempty `NO_COLOR` disables color. Windows consoles without virtual
terminal processing also omit colors. Combining `--plain` and `--json`
is a usage error.

JSON contains `package`, `source`, `branch`, `status`, `local_commit`,
`remote_commit`, `cache_hit`, `ahead` and `behind`. The optional `remote`
label contains only the host and escaped path for HTTPS and SSH URLs.
On failure, diagnostics remain on stderr.

Detailed modes count commits unique to the extracted and fetched
revisions with one local Git operation. No additional fetch is needed.
Counts describe history, while status also considers tree equality.

### Plain output

Successful single-package plain inspections write a single line to standard output.

```text
<package>: <status>
```

Diagnostics are written to standard error.

| Exit code | Meaning |
|---|---|
| `0` | Inspection completed successfully. |
| `1` | Configuration, extraction, inspection or cleanup failure, or deadline expiration. |
| `2` | Invalid command-line arguments. |
| `130` | Execution interrupted by the user. |

All six synchronization statuses return exit code `0`.

An available update, a distribution ahead of the source,
divergent histories and unrelated histories are valid
inspection results.

The exit code indicates whether the inspection completed
successfully.

The internal `Unknown` status represents an unsuccessful
inspection and is never printed as a successful result.

## Error handling

### Invalid arguments

NomadeDist reports command-specific diagnostics for common
argument errors and writes them to standard error.

For example, running `nomade-dist status` without a package
name or `--all` produces the following diagnostic.

```text
Missing package name. Run nomade-dist status --help.
```

An unknown option may produce the following diagnostic.

```text
Unknown option "--invalid". Run nomade-dist status --help.
```

Conflicting output formats produce the following diagnostic.

```text
Options --json and --plain cannot be used together.
```

Combining a package name with `--all` produces the following
diagnostic.

```text
A package name cannot be combined with --all.
```

NomadeDist restricts the display of unrecognized arguments to
reduce accidental disclosure of sensitive values and terminal
control sequences. Some invalid arguments produce a generic
diagnostic.

Exit code: `2`.

### Missing or invalid configuration

Configuration failures preserve the associated file path
and underlying diagnostics.

Examples include malformed JSON, invalid package definitions
and duplicate distribution destinations.

Exit code: `1`.

### Unknown package

```text
package not found: "unknown"
```

Exit code: `1`.

### Extraction failure

Extraction failures include the requested package identifier
and the underlying error.

```text
extract package "core": <error>
```

Possible causes include shallow repositories, invalid source
revisions and missing package directories.

Exit code: `1`.

### Inspection failure

Remote inspection failures may occur when a repository is
unavailable, a branch is missing from a nonempty repository, authentication fails
or a transport restriction prevents access.

NomadeDist reports a diagnostic on standard error and limits
the disclosure of underlying Git error details.

Each Git fetch operation has a default timeout of 30 seconds.
When a fetch exceeds its deadline, NomadeDist reports the
following diagnostic.

```text
Fetching the remote branch timed out.
Check your network connection and try again.
```

Check the destination availability, network connection and
Git transport configuration before retrying.

The fetch timeout applies independently to each fetch operation.
Local package extraction and subtree computation are outside
this timeout.

Exit code: `1`.

## Cancellation and interruption

The CLI uses `signal.NotifyContext()` to handle operating
system interrupt signals.

Pressing `Ctrl+C` requests cancellation of the active operation.

The execution context is propagated through package extraction,
remote fetching and distribution inspection.

A recognized interruption produces the following diagnostic.

```text
interrupted
```

Exit code: `130`.

Signal resources are released before the executable exits.

Context deadline expiration is handled separately from user
interruption and returns exit code `1`.

Each Git fetch operation uses a dedicated 30-second timeout.
An earlier parent context deadline takes precedence, and
explicit cancellation propagates to the active operation.

The timeout applies to the individual Git fetch operation.
The complete status command may take longer because package
extraction, local validation and cleanup have separate
execution lifetimes.

Temporary reference cleanup uses an independent five-second
timeout so that cleanup can continue after cancellation or
deadline expiration.

The CLI currently provides no command-line option for
configuring these timeouts.

### Cleanup failures

Remote fetching uses isolated temporary Git references.

Cleanup runs with an independent context and a bounded timeout,
allowing it to continue after cancellation of the original
operation.

Cleanup failures are represented by `git.CleanupError`.

When interruption and cleanup failure occur together, the CLI
preserves the cleanup diagnostic alongside the interruption
message.

The interruption exit code remains `130`.

A standalone cleanup failure is reported as an inspection
failure.

See [Remote distribution inspection](remote-inspection.md)
for temporary reference management and cleanup behavior.

## Extraction cache

The command uses cached subtree extraction to avoid repeating
previously validated extraction work.

Cache entries are associated with resolved source commits
and package prefixes.

Running the command repeatedly against the same source
revision can reuse an existing extraction result.

Remote inspection still fetches the configured distribution
branch to obtain its current commit.

See [Subtree extraction cache](subtree-cache.md) for cache
storage, validation and performance details.

## Repository effects

The command preserves the existing working tree and index
during normal operation.

It does not intentionally modify the following repository state.

- Current branch.
- Existing local branches.
- Existing tags.
- Existing `FETCH_HEAD` contents.
- Permanent remote configuration.

The command may create or retain the following Git objects
and references.

- Extracted package commits.
- Persistent subtree cache references.
- Fetched distribution objects.
- Temporary fetch references during execution.

Temporary references are removed after fetching when cleanup
succeeds.

Persistent extraction cache references may remain available
after execution or interruption.

## Building and running

Build the executable from the NomadeDist project root.

```sh
go build ./cmd/nomade-dist
```

The generated executable is named `nomade-dist` on Linux
and `nomade-dist.exe` on Windows.

Place the executable on the system PATH or invoke it through
its absolute path from the target monorepo.

### Linux

```sh
nomade-dist status core
echo $?
```

### Windows PowerShell

```powershell
nomade-dist.exe status core
$LASTEXITCODE
```

## Testing

CLI tests cover argument handling, configuration loading,
package lookup and error reporting.

Integration tests use isolated temporary Git repositories
to reproduce synchronization statuses without
contacting external Git hosting services.

Each integration fixture receives an independent working
directory, allowing tests to run concurrently without changing
the process working directory.

Additional tests cover context cancellation, deadline expiration,
signal resource cleanup and joined Git errors.

Run the CLI test suite.

```sh
go test -count=1 -shuffle=on -cover -timeout 180s ./internal/cli
```

Run the status command tests independently.

```sh
go test -count=1 -v -run '^TestRunStatus' ./internal/cli
```

Run context and signal handling tests.

```sh
go test -count=1 -v -run '^Test(ReportContextError|RunWithSignals)' ./internal/cli
```

## Current limitations

Use a single identifier or `--all`. Bulk inspection resolves HEAD once,
uses at most four workers and reports packages in lexicographic order.
Each branch is observed at its own fetch time. Failures appear as
`failed` with diagnostics on stderr and yield exit code 1. Other package
results remain available. JSON output is an array of package, source,
branch and status fields with an error field on failed rows.

The following capabilities are outside its current scope.

- Automatic configuration file discovery in parent directories.
- Custom configuration file paths.
- Custom source revisions.
- Inspection of uncommitted changes.
- Status-dependent failure codes for CI enforcement.
- Distribution preparation and publication.

## Related documentation

- [Package configuration](package-configuration.md)
- [Distribution comparison](distribution-comparison.md)
- [Remote distribution inspection](remote-inspection.md)
- [Git transport policy](git-transport.md)
- [Subtree extraction cache](subtree-cache.md)
