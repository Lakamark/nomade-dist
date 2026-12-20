# Local distribution preparation

Run this command at the root of a configured monorepo.

```sh
nomadrelay-dist prepare core
```

The command reads [nomadrelay-dist.json](package-configuration.md),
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

## Review and lifecycle

```sh
git show --stat refs/nomadrelay/prepared/core
git for-each-ref --format="%(refname) %(objectname)" refs/nomadrelay/prepared/
```

The command uses a create-only Git update with dereferencing disabled.
Concurrent writers cannot replace an existing preparation. The reference
is local to the Git repository, shared across linked worktrees and
independent of the subtree cache. The checkout, index and remote branch
remain unchanged. No publication command is included.

The reference records only the extracted commit. Neither the destination
nor the remote state is locked. Recheck both before any future publication.
If interrupted during a write, inspect the reference before retrying.

To intentionally discard a reviewed preparation, substitute its full
object ID for the placeholder below. Git rejects deletion if the
reference has changed to a different commit since review.

```sh
git update-ref --no-deref -d refs/nomadrelay/prepared/core REVIEWED_COMMIT_ID
```
