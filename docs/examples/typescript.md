# Distribute a TypeScript package

Keep `package.json` and the required sources inside `packages/ui-kit`. Check `exports` and `types` against the files that will reach the destination. If they point to ignored build output, arrange a separate build step. NomadeDist does not run npm scripts.

Save this mapping in `nomade-dist.json` at the monorepo root.
Replace the example URL with your existing distribution repository.

```json
{
  "packages": {
    "ui-kit": {
      "prefix": "packages/ui-kit",
      "remote": "https://github.com/example/ui-kit.git",
      "branch": "main"
    }
  }
}
```

```sh
git ls-tree -r --name-only HEAD packages/ui-kit
nomade-dist status ui-kit --plain
```

The Git listing shows committed files with the source prefix.
Distribution removes the `packages/ui-kit/` prefix. If the result is
`update available`, follow the [review workflow](../getting-started.md)
using `ui-kit` as the package ID.

See [PHP, TypeScript and Go in one monorepo](mixed-monorepo.md) to manage all three packages with one configuration file.
