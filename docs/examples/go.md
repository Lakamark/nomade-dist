# Distribute a Go package

For an independent Go module, keep `go.mod` inside `packages/metrics`. Match the module path to the destination import path. Check for local `replace` directives that point outside the directory. A workspace at the monorepo root will be excluded.

Save this mapping in `nomade-dist.json` at the monorepo root.
Replace the example URL with your existing distribution repository.

```json
{
  "packages": {
    "metrics": {
      "prefix": "packages/metrics",
      "remote": "https://github.com/example/metrics.git",
      "branch": "main"
    }
  }
}
```

```sh
git ls-tree -r --name-only HEAD packages/metrics
nomade-dist status metrics --plain
```

The Git listing shows committed files with the source prefix.
Distribution removes the `packages/metrics/` prefix. If the result is
`update available`, follow the [review workflow](../getting-started.md)
using `metrics` as the package ID.

See [PHP, TypeScript and Go in one monorepo](mixed-monorepo.md) to manage all three packages with one configuration file.
