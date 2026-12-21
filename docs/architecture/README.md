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

## Publication

[Preparation](../prepare-command.md) records the extracted commit and
metadata about the inspected destination. [Simulation](../publish-dry-run.md)
rechecks the snapshot. [Publication](../publish.md) checks the expected
remote tip and verifies the result before cleaning up the preparation.
