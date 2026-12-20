# Publication simulation

Run from the configured monorepo root after [local preparation](prepare-command.md).

```sh
nomadrelay-dist publish core --dry-run --plain
```

Example result:

```text
core: dry run: would publish a0eb46c to main (no push)
```

## What is checked

1. Load the selected package and extract its committed subtree at HEAD.
2. Verify that the prepared commit matches this extraction. Check the
   saved fingerprint before contacting the configured remote.
3. Fetch the configured branch and compare its tip to the saved remote
   commit. Even a compatible remote advance invalidates the snapshot.
4. Require an update with shared history and different contents.
5. Recheck the preparation before reporting success.

The destination check compares configured strings. It cannot detect a
change in the repository behind the same URL, Git URL rewrites or a
different working directory resolving the same relative path. The result
describes the observed state and does not reserve the remote branch.

## Output and side effects

The [display options](status-command.md#options) apply. JSON success
includes `dry_run: true`, `prepared_ref`, the local and remote commits,
and the status observed before any publication. Failures write to stderr.

| Exit | Meaning |
|---|---|
| 0 | Simulation succeeded or help was requested. |
| 1 | Missing, invalid or stale preparation, inspection failure or other operational error. |
| 2 | Invalid usage, including combining `--dry-run` and `--yes`. |
| 130 | Recognized interruption. |

The simulation never executes Git push. It does
not test push credentials, protected branch rules or server hooks.
It leaves the prepared pair in place. As with status, inspection may
populate the local subtree cache and fetch objects into the Git database.

If the snapshot is stale, inspect the changes and review both references
before discarding or recreating the preparation. Use [confirmed publication](publish.md) only after reviewing the result.
