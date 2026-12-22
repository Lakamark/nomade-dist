# Local distribution preparation

Run this command at the root of a configured monorepo.

```sh
nomade-dist prepare core
```

The command reads [nomade-dist.json](package-configuration.md),
extracts the package from the committed HEAD and inspects the remote
branch once. It uses the [same comparison rules](distribution-comparison.md)
as `status`. Uncommitted changes are excluded.

## Decisions

| Observed status | Action | Exit |
|---|---|---|
| Update available | Create a local reference pointing to the extracted commit. | 0 on success |
| Up to date | Leave all prepared references unchanged. | 0 |
| Distribution ahead | Refuse preparation. | 1 |
| Diverged histories | Refuse preparation. | 1 |
| Unrelated histories | Refuse preparation. | 1 |

A missing remote branch or an inspection failure stops preparation.
Invalid usage returns 2. Recognized interruptions return 130.
An existing prepared reference blocks creation even if it points to
the same commit. An up-to-date result does not remove an old preparation.

## Existing preparations

NomadeDist never automatically replaces an existing preparation.

When an update is available and an existing preparation matches
the current extraction, package configuration and observed remote
commit, the command reports the following diagnostic.

```text
Package "core" is already prepared.
Run nomade-dist discard core before preparing it again.
```

The command returns exit code `1`. The existing preparation and
its metadata remain unchanged.

Review the prepared commit before deciding whether to publish
or discard it.

```sh
git show --stat refs/nomadrelay/prepared/core
nomade-dist publish core --dry-run
```

If the preparation is obsolete, incomplete or inconsistent,
NomadeDist may report a reference creation failure instead.
Inspect both preparation references before attempting recovery.

See [Review and lifecycle](#review-and-lifecycle) for details.

## Output

The command accepts the [status display options](status-command.md#options).
For example, a successful creation with `--plain` prints:

```text
core: prepared refs/nomadrelay/prepared/core
```

An up-to-date result prints `core: up to date`. Failures write diagnostics
to stderr. With `--json`, the `status` field describes the inspection
before preparation. Only a successful creation includes `prepared_ref`.
The `local_commit` field is the exact object ID pinned by that reference.

## Remote inspection timeout

Preparation requires a successful inspection of the configured
remote branch.

Each Git fetch operation has a default timeout of 30 seconds.
Local package extraction and subtree computation are outside
this timeout.

If the fetch times out, preparation stops with exit code `1`.
No new preparation references are created, and existing
preparations remain unchanged.

A recognized user interruption returns exit code `130`.

Temporary fetch references are cleaned up using an independent
five-second timeout. Cleanup failures are reported separately.

See [Remote distribution inspection](remote-inspection.md)
for the underlying Git behavior.

## Review and lifecycle

```sh
git show --stat refs/nomadrelay/prepared/core
git for-each-ref --format="%(refname) %(objectname)" refs/nomadrelay/prepared/
```

A create-only Git transaction writes two local references together.

- `refs/nomadrelay/prepared/core` points to the extracted commit.
- `refs/nomadrelay/preparation-meta/core` points to a versioned blob
  containing the observed remote commit and a fingerprint of the package
  name, prefix, configured remote string, branch and extracted commit.

The blob does not store the remote URL. The references are shared across
linked worktrees. A conflict on either reference prevents creation of
both. The checkout, index and remote branch remain unchanged.

Use [publish --dry-run](publish-dry-run.md) to check the snapshot.
After interruption inspect both references before retrying.

### Discard a reviewed preparation

Inspect the prepared commit before discarding it. Run the following
command in the local monorepo only when you want to remove the pair.

```sh
nomade-dist discard core
```

There is no confirmation prompt. The command removes the current pair
for that name, including in linked worktrees. It works offline even
after the package configuration changes or disappears. It leaves the
checkout, index, subtree cache and other packages alone.

Plain success prints `core: discarded`. Use `--json` for `package`,
`status` and `discarded_commit`, or `--verbose` for the full ID on
stderr. The usual `--plain` and `--no-color` options are available.
There is no discard simulation.

Git verifies both object IDs observed during this command in one
transaction. If either ID changes before deletion, the transaction
fails. This does not lock the pair between manual review and invocation.
An absent preparation, missing half, symbolic reference, incorrect object
type or invalid metadata format returns exit code 1. The command checks
metadata structure only. It does not revalidate the original destination.
Invalid usage returns 2 and recognized cancellation returns 130.

### Inspect an incomplete or legacy preparation

After an interruption or a failed discard, inspect both references.

```sh
git for-each-ref --format="%(refname) %(objectname) %(objecttype) %(symref)" refs/nomadrelay/prepared/core refs/nomadrelay/preparation-meta/core
```

Legacy preparations created before metadata support have only the
commit reference. For a confirmed legacy preparation, replace
`COMMIT_ID` with its reviewed full commit ID and remove that single ref
with `git update-ref --no-deref -d refs/nomadrelay/prepared/core COMMIT_ID`.
