# Remote distribution inspection

NomadeDist inspects a remote distribution branch without
configuring a permanent remote, switching branches or modifying
the working tree.

The inspector retrieves the remote commit through an isolated
temporary reference and compares it with an extracted package
commit.

## Usage

```go
status, err := inspector.InspectRemote(
    ctx,
    extractedCommit,
    remote,
    branch,
)
```

The extracted revision must be available in the local repository.

The remote identifies the distribution repository, and the
branch specifies a branch name relative to `refs/heads/`.

For example:

```go
status, err := inspector.InspectRemote(
    ctx,
    extractedCommit,
    "https://github.com/Lakamark/nomad-relay-core.git",
    "main",
)
```

The inspection returns a synchronization status without
preparing or publishing a distribution.

See [Distribution comparison](distribution-comparison.md)
for synchronization rules and status definitions.

## Architecture

| Component | Responsibility |
|---|---|
| `distribution.Inspector` | Coordinate inspection and determine synchronization status. |
| `distribution.Repository` | Define the repository operations required by the inspector. |
| `git.Repository` | Retrieve remote commits and manage temporary references. |
| `git.CommandError` | Preserve Git command failures and underlying errors. |

The distribution package remains independent of Git command
execution and transport configuration.

## Inspection workflow

```mermaid
sequenceDiagram
    participant Caller
    participant Inspector
    participant Repository
    participant Git

    Caller->>Inspector: InspectRemote()
    Inspector->>Repository: IsShallow()
    Repository-->>Inspector: Repository state

    Inspector->>Repository: ResolveCommit(extracted)
    Repository-->>Inspector: Extracted commit ID

    Inspector->>Repository: FetchBranch(remote, branch)
    Repository->>Repository: Validate arguments
    Repository->>Repository: Build fetch environment
    Repository->>Repository: Generate temporary reference

    Repository->>Git: Fetch remote branch
    Repository->>Git: Resolve temporary reference
    Git-->>Repository: Distribution commit ID

    Repository->>Git: Delete temporary reference
    Git-->>Repository: Cleanup result

    Repository-->>Inspector: Distribution commit ID
    Inspector->>Inspector: Compare resolved commits
    Inspector-->>Caller: Synchronization status
```

The diagram describes the successful execution path.

The inspector rejects shallow local repositories and resolves
the extracted revision before performing remote operations.

The fetched commit identifier is passed directly to the shared
comparison logic.

## Temporary references

Each fetch operation generates a temporary reference under
the following namespace.

```text
refs/nomadrelay/fetch/<identifier>
```

The identifier consists of 16 cryptographically random bytes
encoded as 32 lowercase hexadecimal characters.

Example:

```text
refs/nomadrelay/fetch/8bd47e53f19043b3a95af21488a710cf
```

Independent identifiers minimize collision risks between
concurrent fetch operations.

The temporary namespace is separate from existing Git references.

| Namespace | Purpose |
|---|---|
| `refs/heads/` | Local branches |
| `refs/remotes/` | Remote-tracking branches |
| `refs/tags/` | Tags |
| `refs/nomadrelay/cache/` | Persistent extraction cache |
| `refs/nomadrelay/fetch/` | Temporary fetch references |

## Fetch operation

The repository executes a Git command equivalent to:

```shell
git fetch \
    --no-tags \
    --no-recurse-submodules \
    --no-write-fetch-head \
    --refmap= \
    -- \
    <remote> \
    refs/heads/<branch>:refs/nomadrelay/fetch/<identifier>
```

| Argument | Purpose |
|---|---|
| `--no-tags` | Disable automatic tag following. |
| `--no-recurse-submodules` | Prevent recursive submodule fetching. |
| `--no-write-fetch-head` | Preserve the existing `FETCH_HEAD` file. |
| `--refmap=` | Ignore configured fetch mappings for the requested reference. |
| `--` | Terminate command option parsing. |

The explicit refspec maps the requested remote branch to the
temporary reference.

After fetching, the repository resolves the reference to a
commit identifier before removing it.

## Transport restrictions

The fetch operation applies transport restrictions through
an isolated child process environment.

Supported protocols are:

- HTTPS
- SSH
- Local file transport

Effective permissions account for Git configuration, inherited
protocol restrictions and user-origin policies.

See [Git transport policy](git-transport.md) for validation
rules, configuration precedence and security boundaries.

## Reference cleanup

Temporary reference cleanup is registered before executing
the fetch command.

The repository attempts cleanup after successful execution,
fetch failures, commit resolution failures, cancellation and
deadline expiration.

The cleanup command is equivalent to:

```shell
git update-ref --no-deref -d <temporary-reference>
```

The `--no-deref` option operates directly on the specified
reference.

Cleanup targets only the reference generated by the current
fetch operation.

### Cleanup context

Cleanup uses `context.WithoutCancel()` and a separate
five-second timeout.

This allows cleanup to proceed when the original context has
already been canceled or its deadline has expired.

The total operation duration may therefore exceed the original
inspection deadline.

### Cleanup failures

A cleanup failure invalidates the fetch result.

The repository returns an empty commit identifier and the
cleanup error.

When both the original operation and cleanup fail,
`errors.Join()` preserves both errors.

Abrupt process termination or reference database failures
may leave temporary references behind.

## Error handling

Remote inspection returns `Unknown` when an operation fails.

Underlying errors remain accessible through `errors.Is()`
and `errors.As()`.

| Failure | Error type or value |
|---|---|
| Shallow local repository | `distribution.ErrShallowRepository` |
| Empty remote | `git.ErrEmptyRemote` |
| Invalid remote | `git.ErrInvalidRemote` |
| Unsupported protocol | `git.ErrUnsupportedRemoteProtocol` |
| Empty branch | `git.ErrEmptyBranch` |
| Invalid branch | `git.ErrInvalidBranch` |
| Git command failure | `*git.CommandError` |
| Non-zero Git exit code | `*exec.ExitError` |
| Cancellation | `context.Canceled` |
| Deadline expiration | `context.DeadlineExceeded` |

For example:

```go
var commandError *git.CommandError

if errors.As(err, &commandError) {
    fmt.Println(commandError.Command)
}
```

## Fetch timeout

Each Git fetch operation uses a dedicated timeout of 30 seconds
by default.

The timeout is implemented through a child context created with
`context.WithTimeout`. It applies to the Git fetch command after
local validation and transport policy resolution.

The following operations are outside the dedicated fetch timeout.

- Remote and branch validation.
- Git transport policy resolution.
- Local subtree extraction.
- Resolution of the fetched commit.
- Temporary reference cleanup.

An earlier parent context deadline takes precedence. Explicit
parent cancellation also propagates to the active fetch operation.

When a fetch exceeds its deadline, the repository operation
returns an error that preserves `context.DeadlineExceeded`.

Callers can identify the timeout using `errors.Is`.

```go
if errors.Is(err, context.DeadlineExceeded) {
    // Handle the expired operation.
}
```

An expired fetch does not cancel its parent context. Callers
can reuse the repository and an active parent context for
subsequent operations.

The timeout applies independently to each fetch, including
remote verification after a successful push.

The complete inspection may take longer than 30 seconds because
local operations and cleanup have separate execution lifetimes.

## Cancellation and deadlines

Callers can control the inspection lifetime through
`context.Context`.

```go
ctx, cancel := context.WithTimeout(
    context.Background(),
    30*time.Second,
)
defer cancel()

status, err := inspector.InspectRemote(
    ctx,
    extractedCommit,
    remote,
    branch,
)
```

The context is propagated through repository operations.

The fetch operation derives its own bounded child context from
the caller's context. The earliest applicable deadline determines
when cancellation is requested.

Explicit cancellation preserves `context.Canceled`, while
deadline expiration preserves `context.DeadlineExceeded`.

Temporary reference cleanup remains independently bounded by
a five-second timeout and can continue after cancellation of
the original operation.

Cleanup failures are preserved alongside the original failure
when both occur.

## Guarantees and limitations

Remote inspection preserves:

- The current branch.
- Working tree contents.
- Staged changes.
- Existing local tags.
- Existing `FETCH_HEAD` contents.
- Unrelated temporary references.

Remote inspection requires permission to write Git objects
and temporary references.

Fetched objects may remain in the local object database after
reference cleanup and remain subject to Git garbage collection.

The inspection reflects the remote branch state observed during
the fetch operation. Subsequent remote changes are outside the
scope of the completed inspection.

The operation does not merge, rebase, prepare or publish
distributions.

## Testing

Integration tests use isolated temporary Git repositories
without requiring external Git hosting services.

Cancellation and deadline tests use a local TCP listener
to simulate an unresponsive remote endpoint.

Run remote inspection tests:

```shell
go test -count=1 -shuffle=on -timeout 180s -run '^TestInspectorInspectRemote' ./internal/distribution
```

Run Git fetch tests:

```shell
go test -count=1 -shuffle=on -timeout 180s -run '^TestRepositoryFetchBranch' ./internal/git
```

Repository-level timeout tests use a silent TCP server bound
to the loopback interface and isolated temporary Git repositories.

The tests cover:

- Expiration of the dedicated fetch timeout.
- Earlier parent context deadlines.
- Explicit cancellation during an active fetch.
- Temporary reference cleanup.
- Successful fetch recovery after a timeout.

These tests do not require an external Git hosting service.

Run the fetch timeout tests independently.

```sh
go test -count=1 -shuffle=on -timeout 60s -run '^TestRepositoryFetchBranch(TimesOut|RespectsParentDeadline|RespectsCancellation|RecoversAfterTimeout)$' ./internal/git
```

## Related documentation

- [Distribution status command](status-command.md)
- [Package configuration](package-configuration.md)
- [Distribution comparison](distribution-comparison.md)
- [Git transport policy](git-transport.md)
- [Subtree extraction cache](subtree-cache.md)
