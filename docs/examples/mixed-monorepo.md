# PHP, TypeScript and Go in one monorepo

Suppose a team maintains a PHP logger, a TypeScript component library
and a Go metrics module in the same Git repository. Each package has
its own destination repository. One `nomade-dist.json` at the monorepo
root describes all three.

## Source layout

| Package ID | Language | Files committed in the monorepo |
|---|---|---|
| [logger](php.md) | PHP | `packages/logger/composer.json`, `packages/logger/src/Logger.php` |
| [ui-kit](typescript.md) | TypeScript | `packages/ui-kit/package.json`, `packages/ui-kit/src/index.ts` |
| [metrics](go.md) | Go | `packages/metrics/go.mod`, `packages/metrics/metrics.go` |

Each prefix becomes the root of its destination. For example,
`packages/metrics/go.mod` becomes `go.mod` in the metrics repository.
The root configuration and the two sibling packages stay outside that split.

## One configuration file

Save the following as `nomade-dist.json`. Replace the example URLs with
your own repositories. Each destination branch must already exist.
For this update workflow, each branch should share history with its
corresponding package split.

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
    },
    "metrics": {
      "prefix": "packages/metrics",
      "remote": "https://github.com/example/metrics.git",
      "branch": "main"
    }
  }
}
```

## Inspect all three packages

Run these commands from the monorepo root after [installing NomadeDist](../installation.md).

```sh
nomade-dist doctor
nomade-dist list
nomade-dist status --all
```

The last command compares all three packages at the same source commit.
Use `nomade-dist status --all --json` for structured results. Inspect
each result separately. A successful comparison can report a pending
update or diverged histories.

## Review just the TypeScript update

Suppose only `packages/ui-kit/src/index.ts` changed in the latest commit
and `ui-kit` reports `update available`. Prepare that package and
simulate publication.

```sh
nomade-dist prepare ui-kit
git ls-tree -r --name-only refs/nomadrelay/prepared/ui-kit
nomade-dist publish ui-kit --dry-run
```

Check that the listing includes `package.json` and `src/index.ts`.
The simulation leaves the preparation available for [review and publication](../publish.md).
These commands leave all three remote branches unchanged.

NomadeDist distributes committed Git contents. Run language-specific
builds, tests and registry releases separately. For example, if the
TypeScript manifest references generated files, make sure your release
process produces them.

See the [configuration rules](../configuration.md) and [command reference](../commands/README.md).
