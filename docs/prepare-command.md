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

Check both full object IDs with the following command.

```sh
git for-each-ref --format="%(refname) %(objectname)" refs/nomadrelay/prepared/core refs/nomadrelay/preparation-meta/core
```

To discard the pair intentionally, replace both placeholders with the
reviewed IDs. The transaction fails if either value changed. This example
works in PowerShell and Bash.

```sh
echo "delete refs/nomadrelay/prepared/core COMMIT_ID
delete refs/nomadrelay/preparation-meta/core BLOB_ID" | git update-ref --no-deref --stdin
```

Preparations created before metadata support have only the first ref.
After review, remove just that legacy reference with
`git update-ref --no-deref -d refs/nomadrelay/prepared/core COMMIT_ID`
and run `prepare` again.
