# Publish a prepared distribution

> [!WARNING]
> Verify ownership or explicit authorization for both repositories and
> permission to publish the extracted history to this branch. Check the
> destination visibility before pushing. See the [repository safety notice](../DISCLAIMER.md).

Publication updates one branch of one distribution repository.
Use a trusted local checkout, Git configuration and transport.
Review the package configuration and the prepared commit first.

```sh
nomade-dist prepare core
git show --stat refs/nomadrelay/prepared/core
nomade-dist publish core --dry-run
```

To authorize a real update interactively, run:

```sh
nomade-dist publish core
```

Check the displayed package, branch and commit IDs. Type lowercase
`yes` and press Enter. Other answers cancel the operation. An interactive
prompt requires terminal input and stderr with no nonempty CI variable.
For automation, `nomade-dist publish core --yes` authorizes a real
write without a prompt. Never combine `--yes` and `--dry-run`.

## Checks and effects

1. Validate the [prepared snapshot](prepare-command.md), including the
   extracted commit and the configured source, destination and branch.
2. Reject remote aliases and URLs changed by Git fetch rewriting. Use
   explicit paths such as `../distribution.git` for local repositories.
3. Fetch once and require the exact tip stored during preparation.
   Only an update with a common history and different contents qualifies.
4. After consent, recheck the configuration and committed source.
   Check ancestry with Git replacements disabled. Verify both prepared
   references with their expected object IDs immediately before the push.
5. Push the immutable extracted ID to one fully qualified branch. A
   branch-specific `--force-with-lease=<ref>:<expected-id>` rejects a
   changed remote tip. The independent ancestry check restricts the
   requested update to a fast-forward. Automatic tag following and
   recursive submodule pushes are disabled.
6. Fetch the branch again. Only when its tip equals the prepared commit
   does the CLI attempt to delete both preparation references in one
   transaction guarded by the original object IDs.

No local branch is checked out. The local reference checks and remote
push are separate operations. Avoid editing configuration, discarding
preparations or moving the source branch while publishing.

## Network operation timeouts

Publication uses independent timeouts for Git network operations.

| Operation | Default timeout |
|---|---:|
| Remote inspection before publication | 30 seconds |
| Git push | 120 seconds |
| Remote verification after publication | 30 seconds |
| Temporary fetch reference cleanup | 5 seconds |

Each timeout applies to its individual operation. The complete
publication workflow may take longer because local validation,
package extraction, interactive confirmation and cleanup have
separate execution lifetimes.

An earlier parent context deadline takes precedence over the
dedicated fetch and push timeouts. Explicit cancellation also
propagates to active operations.

The push timeout is released before remote verification begins.
Verification uses the original parent context and receives its
own independent fetch timeout.

The CLI currently provides no command-line option for changing
these timeout values.

## Results and recovery

Plain success prints `core: published`. JSON success includes
`published: true`, `status: "published"` and the verified commit IDs.
Success returns 0. Operational failures and declined confirmation return
1. Invalid arguments or missing noninteractive consent return 2.
A recognized interruption returns 130.

**An error does not prove that the remote branch stayed unchanged.**
The connection may have failed after the server accepted the push, or
local verification or cleanup may have failed. There is no automatic
retry or rollback. Inspect the remote and both local references before
deciding whether to retry or discard a stale pair.

```sh
nomade-dist status core --verbose
git for-each-ref --format="%(refname) %(objectname)" refs/nomadrelay/prepared/core refs/nomadrelay/preparation-meta/core
```

Compare full commit IDs. Matching trees alone can also produce an
up-to-date result. If the remote has advanced, review the new history
before [discarding](prepare-command.md#discard-a-reviewed-preparation)
and preparing another update.

### Remote inspection timeout

If the initial remote inspection times out, publication stops
before the push begins.

```text
Fetching the remote branch timed out.
Check your network connection and try again.
```

The existing preparation remains available. Check connectivity,
review the configured destination and repeat the dry run before
attempting publication.

Exit code: `1`.

### Push timeout

A push timeout leaves the publication outcome uncertain.
The remote server may have accepted the update before the
connection was interrupted.

```text
Push timed out. The remote branch may have been updated.
Verify the remote branch before retrying.
```

NomadeDist preserves the local preparation and its metadata.
It does not automatically retry the push or roll back the
remote branch.

Inspect the destination before deciding how to proceed.

Exit code: `1`.

### Remote verification timeout

A successful Git push is followed by an independent fetch
to verify the remote branch.

If that fetch times out, NomadeDist reports the following
diagnostic.

```text
Push completed, but remote verification timed out.
The local preparation was preserved.
Verify the remote branch before retrying.
```

The push completed successfully, but NomadeDist could not
confirm the resulting remote branch tip. Both preparation
references are retained for manual recovery.

No additional push is attempted automatically.

Exit code: `1`.

### Recovery after a network failure

Restore connectivity and inspect the current distribution state.

```sh
nomade-dist status core --verbose
git rev-parse --verify refs/nomadrelay/prepared/core
git cat-file -p refs/nomadrelay/preparation-meta/core
```

Compare the full remote commit ID with the prepared commit ID
and the original remote target recorded during preparation.

| Observed remote state | Recommended action |
|---|---|
| Matches the prepared commit | Confirm the published contents and discard the reviewed local preparation if it is no longer needed. |
| Matches the original remote target | Review the preparation and repeat the dry run before retrying publication. |
| Points to another commit | Inspect the remote history and reassess the preparation. |
| Cannot be determined | Preserve the preparation and restore connectivity before taking further action. |

An `up to date` status alone does not establish commit identity.
Different commits may contain identical trees.

Never automatically discard a preparation or retry a publication
solely because a network operation failed.

### User interruption

A recognized user interruption returns exit code `130`.

An interruption during a push may leave the remote state
uncertain. Follow the same recovery procedure as for a push
timeout.

An interruption during remote verification may occur after
the remote branch has already been updated.

Independent temporary reference cleanup failures are reported
separately when applicable.
