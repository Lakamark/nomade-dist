# Inspect your first package

Start with a full Git checkout and an existing distribution branch
that shares the package's extracted history. For a new project, establish
that branch separately before using this workflow. A branch initialized
with an independent README commit has unrelated history.

1. [Install NomadeDist](installation.md) and open the source monorepo root.
2. [Configure the package](configuration.md). The commands below use the ID `logger`.
3. Check what Git has committed and what NomadeDist will inspect.

```sh
git status --short
git ls-tree HEAD packages/logger
nomade-dist doctor
nomade-dist list
nomade-dist status logger --plain
```

If the result is `logger: up to date`, you are done. For `update available`,
prepare the update locally and inspect the extracted commit.

```sh
nomade-dist prepare logger
git show --stat refs/nomadrelay/prepared/logger
git ls-tree -r --name-only refs/nomadrelay/prepared/logger
nomade-dist publish logger --dry-run
```

Check that the destination, branch and files match your intent.
The simulation leaves the preparation in place. It cannot verify write
access. Choose [publish](publish.md) only when ready to update the remote,
or [discard](prepare-command.md#discard-a-reviewed-preparation) to remove
the local preparation. For other results, see [troubleshooting](troubleshooting.md).
