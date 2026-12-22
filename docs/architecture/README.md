# How NomadeDist works

| Package | Responsibility |
|---|---|
| `cmd/nomade-dist` | Start the executable and propagate the CLI exit code. |
| `internal/cli` | Parse arguments, handle signals, coordinate commands and render results. |
| `internal/workflow` | Coordinate package extraction, inspection, preparation and publication. |
| `internal/config` | Read JSON, validate configuration and look up packages. |
| `internal/distribution` | Define packages, compare histories and inspect distributions. |
| `internal/git` | Execute Git commands, resolve revisions, extract and cache subtrees, fetch branches and clean up references. |
| `internal/testutil` | Provide shared Git fixtures and test helpers. |
| `internal/job` | Manage external process execution, Windows Job Object isolation, cancellation and process termination synchronization. |

The configuration loader builds package definitions through
`distribution.NewPackage`. The distribution inspector defines its
repository interface. The Git package implements that interface
without importing the distribution package.

Git errors preserve command diagnostics and underlying errors.
Typed cleanup errors let the CLI distinguish a failed cleanup from
cancellation of the original operation.

## Git behavior

### Package extraction and caching

The tool uses `git subtree split` to preserve package history and
verifies the extracted tree against the source subtree. It stores
validated results in local Git references under
`refs/nomadrelay/cache/subtree/` for reuse across runs.

The cache supports atomic writes and concurrent access. Cold-cache
extraction reuses resolved commits. See the
[Subtree extraction cache](../subtree-cache.md) for integrity checks
and benchmarks.

### Local and remote inspection

The internal inspector can compare an extracted commit with a local
revision or a remote branch. Both modes use the same
[distribution comparison rules](../distribution-comparison.md).
The CLI uses remote inspection. The internal `Unknown` value does not
represent a successful CLI result.

Remote inspection fetches into an isolated reference under
`refs/nomadrelay/fetch/`. It requires no permanent remote configuration
and preserves the current branch, working tree, existing tags and
`FETCH_HEAD`. Fetched objects may remain in the local object database
after reference cleanup.

The result reflects the branch state observed during the fetch.
The command does not merge, rebase or push commits.

HTTPS, SSH and local file transport are subject to Git configuration
and inherited environment permissions. See
[Remote distribution inspection](../remote-inspection.md) and
[Git transport policy](../git-transport.md).

### Network operation timeouts

The `internal/git` package defines independent timeout policies
for Git fetch and push operations.

| Operation | Default timeout |
|---|---:|
| Git fetch | 30 seconds |
| Git push | 120 seconds |
| Temporary fetch reference cleanup | 5 seconds |

Fetch and push operations derive bounded child contexts from
the caller's context using `context.WithTimeout`.

An earlier parent deadline takes precedence. Explicit parent
cancellation propagates to the active operation.

The dedicated network timeouts exclude local subtree extraction,
revision resolution and preparation validation.

Temporary reference cleanup uses an independent bounded context
derived through `context.WithoutCancel`. This allows cleanup to
continue after the original operation has been canceled or its
deadline has expired.

The `internal/job` package manages external process execution
and platform-specific cancellation behavior.

### Error propagation and diagnostics

The Git layer preserves underlying errors so callers can use
`errors.Is` and `errors.As` to identify failure conditions.

- `context.Canceled` represents explicit cancellation.
- `context.DeadlineExceeded` represents deadline expiration.
- `git.CommandError` identifies a failed Git command.
- `git.CleanupError` identifies an independent cleanup failure.

The CLI translates recognized failure conditions into public
diagnostics while limiting disclosure of underlying Git output.

Independent cleanup failures remain visible alongside the
primary operation failure.

## Publication

[Preparation](../prepare-command.md) records the extracted commit and
metadata about the inspected destination. [Simulation](../publish-dry-run.md)
rechecks the snapshot. [Publication](../publish.md) checks the expected
remote tip and verifies the result before cleaning up the preparation.

### Preparation integrity

Preparation creates the extracted commit reference and its
associated metadata reference in a single create-only Git
transaction.

When reference creation fails, NomadeDist checks whether an
existing preparation matches the current extraction,
configuration and expected remote target.

A matching preparation produces `git.ErrAlreadyPrepared`.
Other reference creation failures retain their underlying
error information.

Existing preparations are never automatically overwritten.

### Publication failure handling

Publication separates the push, remote verification and local
preparation cleanup into distinct stages.

The push and verification fetch use independent child contexts
derived from the original caller context.

The Git layer distinguishes three recovery conditions.

| Error | Meaning |
|---|---|
| `git.ErrPublishUncertain` | The push failed or was interrupted and the remote outcome requires verification. |
| `git.ErrPublishVerificationFailed` | The push completed but the subsequent remote inspection failed. |
| `git.ErrPublishCleanupFailed` | Publication was verified but local preparation cleanup failed. |

A remote verification timeout preserves both preparation
references. NomadeDist does not automatically retry the push
or roll back the remote branch.

Preparation references are removed only after successful
verification of the expected remote commit, using a Git
transaction guarded by the original reference object IDs.

See [Publication and recovery](../publish.md) for operational
guidance.
