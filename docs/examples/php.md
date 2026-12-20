# Distribute a PHP package

Keep `composer.json` and `src/` inside `packages/logger`. Check that the autoload paths in the package manifest resolve from that directory. A root Composer manifest outside the prefix will be excluded.

Save this mapping in `nomade-dist.json` at the monorepo root.
Replace the example URL with your existing distribution repository.

```json
{
  "packages": {
    "logger": {
      "prefix": "packages/logger",
      "remote": "https://github.com/example/logger.git",
      "branch": "main"
    }
  }
}
```

```sh
git ls-tree -r --name-only HEAD packages/logger
nomade-dist status logger --plain
```

The Git listing shows committed files with the source prefix.
Distribution removes the `packages/logger/` prefix. If the result is
`update available`, follow the [review workflow](../getting-started.md)
using `logger` as the package ID.

See [PHP, TypeScript and Go in one monorepo](mixed-monorepo.md) to manage all three packages with one configuration file.
