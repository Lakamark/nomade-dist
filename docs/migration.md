# Migrate from NomadRelay Dist

The repository is now [Lakamark/nomade-dist](https://github.com/Lakamark/nomade-dist).
Your existing checkout directory can keep its name.

## Tool checkout

Check `git remote -v` first. If origin points to the former upstream
over HTTPS, update it and fetch the branches.

```sh
git remote set-url origin https://github.com/Lakamark/nomade-dist.git
git fetch origin
```

For SSH use `git@github.com:Lakamark/nomade-dist.git`. Keep custom fork
remotes intact. [Rebuild](installation.md) from the renamed revision.
Update build scripts from `./cmd/nomadrelay-dist` to `./cmd/nomade-dist`
and replace invocations of `nomadrelay-dist` with `nomade-dist`.

## Source monorepo

Rename `nomadrelay-dist.json` to `nomade-dist.json`. The contents stay
the same. If both files exist, compare them first and preserve the
intended destinations. Update CI steps that generate the file.

The namespace `refs/nomadrelay/` remains unchanged. Keep the cache,
prepared commits and metadata in place. Check `nomade-dist doctor`
and `nomade-dist list`. For an existing preparation, review it with
[publication simulation](publish-dry-run.md) before any push.
