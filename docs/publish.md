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
