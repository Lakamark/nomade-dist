# NomadRelay Dist

NomadRelay Dist is an experimental Go tool for extracting packages from the
[NomadRelay monorepo](https://github.com/Lakamark/nomad-relay) while preserving
their Git history.

The first target is `packages/core`. The goal is to verify that an extracted
commit contains exactly the package files, then measure how much work repeated
extractions can reuse.

## Current status

The CLI supports `--help` and `-h`. Distribution commands are still in
development. The CLI does not currently extract packages, create preparation
branches or publish changes.

The internal Git package can already:

- Run Git in a specified working directory with context cancellation.
- Preserve Git diagnostics and exit codes through structured errors.
- Resolve HEAD, commit trees and package subtrees.
- Detect shallow repositories.

## Getting started

Install Go 1.27.5 or later and make sure Git is on your PATH. The project
uses the Go standard library and invokes the installed Git executable.

From the repository root, run:

```sh
go version
git --version
go run ./cmd/nomadrelay-dist --help
```

Expected output:

```text
Usage: nomadrelay-dist <command> <package>
```

The compiled CLI writes help to standard output and exits with code 0.
Missing or unsupported arguments print usage to standard error and exit
with code 2.

## Development

```sh
go fmt ./...
go build ./...
go test -count=1 -timeout 15s ./...
go vet ./...
```

Run the Git tests independently and inspect the package API:

```sh
go test -count=1 -v -timeout 15s ./internal/git
go doc ./internal/git.Repository
```

The tests use temporary repositories. A timeout test opens a local TCP
listener to simulate an unresponsive Git server without contacting GitHub.

## Planned experiments

1. Extract Core from a fixed source commit using Git subtree.
2. Compare the extracted root tree with the source subtree and verify history.
3. Benchmark the Go and PHP tools against the same revision on the same machine.
4. Measure cold and cached runs separately, keeping network time separate
   from local extraction time.

## Documentation

- [Subtree extraction cache](docs/subtree-cache.md)