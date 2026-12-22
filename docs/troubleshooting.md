# Troubleshooting

Start in the monorepo root with `nomade-dist doctor` and
`nomade-dist list`. Neither command verifies remote permissions.

| Symptom | Next step |
|---|---|
| Executable missing | Run the binary by its full path and check [installation](installation.md). |
| Configuration missing or invalid | Check the working directory, [filename and mapping](configuration.md). After an upgrade see [migration](migration.md). |
| Git reports a shallow checkout | Confirm with `git rev-parse --is-shallow-repository`. Fetch full history from the source repository before retrying. |
| Package changes are missing | Compare `git status --short` with `git ls-tree -r HEAD packages/logger` using your prefix. Only committed changes count. |
| Fetch fails | Check the URL, branch, credentials and [transport policy](git-transport.md). |
| Fetch times out | Check network connectivity, destination availability and Git transport configuration. The default fetch timeout is 30 seconds. |
| Push times out | The remote branch may have changed. Inspect the destination and follow [publication recovery](publish.md#push-timeout) before retrying. |
| Remote verification times out | The push completed, but the remote tip remains unconfirmed. Follow [verification recovery](publish.md#remote-verification-timeout). |
| Missing package name | Provide a configured package identifier. Run `nomade-dist list` to inspect available packages. |
| Unknown command or option | Run `nomade-dist --help` or `nomade-dist <command> --help` to inspect supported arguments. |
| Conflicting options | Remove incompatible options such as `--json` with `--plain`, or `--dry-run` with `--yes`. |
| Duplicate option | Remove repeated options when the command reports that an option was specified more than once. |
| Distribution ahead or histories diverged | Inspect the destination changes and reconcile them with the source before preparing again. |
| Unrelated histories | Verify the prefix and destination. Equal files alone do not establish shared history. |
| A preparation already exists | Inspect the [preparation pair](prepare-command.md). Discard only if you intend to remove it. |
| Publication interrupted or verification failed | Check the remote tip and local preparation before retrying. Follow [publication recovery](publish.md). |

A zero exit code from `status` means the comparison ran successfully.
Use the [reported status](commands/README.md#reading-the-result) to decide
whether an update is available.

## Network timeouts

NomadeDist applies independent timeouts to Git fetch and push
operations.

| Operation | Default timeout |
|---|---:|
| Fetch | 30 seconds |
| Push | 120 seconds |
| Post-publication verification fetch | 30 seconds |

These limits apply to individual Git operations. Local subtree
extraction may take longer, particularly when the extraction
cache is empty.

When an operation times out:

1. Check your network connection.
2. Confirm that the destination repository is available.
3. Verify the configured branch and repository permissions.
4. Check your Git transport and proxy configuration.
5. Inspect the remote state before retrying a publication.

Network timeouts return exit code `1`. Recognized user
interruptions return exit code `130`.

## Recovering an existing preparation

When NomadeDist reports the following diagnostic, an existing
preparation matches the current update.

```text
Package "core" is already prepared.
Run nomade-dist discard core before preparing it again.
```

Inspect the prepared commit and simulate publication.

```sh
git show --stat refs/nomadrelay/prepared/core
nomade-dist publish core --dry-run
```

If you have reviewed the preparation and intentionally want
to replace it, discard it before preparing another update.

```sh
nomade-dist discard core
nomade-dist prepare core
```

Discarding a preparation removes its local references without
a confirmation prompt. It does not modify the remote branch.

See [Local preparation](prepare-command.md) for incomplete
preparations and metadata conflicts.

## Recovering from an uncertain publication

A failed or interrupted push may have updated the remote branch.

Inspect the current distribution state before taking further
action.

```sh
nomade-dist status core --verbose
git rev-parse --verify refs/nomadrelay/prepared/core
```

Compare the full commit identifiers. Preserve the preparation
until the remote state has been established.

Do not automatically retry, force-push or discard the
preparation as a recovery shortcut.

See [Publication and recovery](publish.md#results-and-recovery)
for the complete recovery procedure.

## Sharing diagnostic information

Review diagnostic output before including it in an issue,
support request or public discussion.

Remove credentials, access tokens, private repository URLs,
personal information and confidential filesystem paths.

NomadeDist limits the disclosure of sensitive Git diagnostics,
but users remain responsible for reviewing the information
they share.
