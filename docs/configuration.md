# Configure a monorepo

Create `nomade-dist.json` in the directory where you run the CLI.
Use the monorepo root. Replace both example URLs with repositories
you control. For an existing distribution, confirm the named branch exists.
For a new distribution, create the remote repository without a README,
license or initial commit. Choose the branch to create and follow the
[initialization guide](commands/README.md#initialize-an-empty-repository).

```json
{
  "packages": {
    "logger": {
      "prefix": "packages/logger",
      "remote": "https://github.com/example/logger.git",
      "branch": "main"
    },
    "ui-kit": {
      "prefix": "packages/ui-kit",
      "remote": "https://github.com/example/ui-kit.git",
      "branch": "main"
    }
  }
}
```

| Field | How to choose it |
|---|---|
| Package ID | Use lowercase kebab-case. The ID is the argument to commands such as `status logger`. |
| `prefix` | Use a committed directory relative to the repository root, with forward slashes even on Windows. Its contents become the destination root. |
| `remote` | Use an explicit Git URL or a permitted local path. Keep credentials out of the file. |
| `branch` | Give the destination branch name, which can differ from the source branch. |

Each remote and branch pair must be unique. Run `nomade-dist list` to
check the mappings, then `nomade-dist status --all` to inspect the branches.
Configuration validation alone cannot establish network access.

See the [full JSON rules](package-configuration.md), [transport policy](git-transport.md)
and [real NomadRelay configuration](../nomade-dist.example.json).

See [PHP, TypeScript and Go in one monorepo](examples/mixed-monorepo.md) for a complete three-package configuration.
