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
| Distribution ahead or histories diverged | Inspect the destination changes and reconcile them with the source before preparing again. |
| Unrelated histories | Verify the prefix and destination. Equal files alone do not establish shared history. |
| A preparation already exists | Inspect the [preparation pair](prepare-command.md). Discard only if you intend to remove it. |
| Publication interrupted or verification failed | Check the remote tip and local preparation before retrying. Follow [publication recovery](publish.md). |

A zero exit code from `status` means the comparison ran successfully.
Use the [reported status](commands/README.md#reading-the-result) to decide
whether an update is available.
