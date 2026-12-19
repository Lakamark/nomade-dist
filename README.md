# NomadRelay Dist

NomadRelay Dist is an experimental Go tool for managing package
distribution from the [NomadRelay monorepo](https://github.com/Lakamark/nomad-relay)
while preserving Git history.

The first distribution target is `packages/core`.

The project aims to provide reliable package extraction, integrity
verification and synchronization inspection through a standalone
executable.

## Current status

NomadRelay Dist is under active development.

The CLI currently supports `--help` and `-h`.

Package distribution commands are still in development.
The CLI does not yet extract packages, inspect remote distributions,
create preparation branches or publish changes.

### Git infrastructure

The internal Git package supports:

- Git command execution with context cancellation and deadlines.
- Structured errors preserving Git diagnostics and exit codes.
- Commit, tree and subtree resolution.
- Shallow repository detection.
- Commit ancestry checks.
- Merge base resolution.

### Package extraction

The extraction implementation supports:

- Package extraction using `git subtree split`.
- Preservation of package history.
- Extracted tree integrity verification.
- Persistent caching through Git references.
- Atomic cache writes.
- Concurrent cache access.

### Distribution comparison

The distribution inspector compares extracted package commits
with distribution commits available in the local repository.

It supports the following synchronization statuses:

| Status | Description |
|---|---|
| `Unknown` | The inspection could not determine a valid status. |
| `UpToDate` | The commits are identical or share history and have identical trees. |
| `UpdateAvailable` | The extracted package is ahead and its contents differ. |
| `DistributionAhead` | The distribution is ahead and its contents differ. |
| `Diverged` | Both histories have diverged and their contents differ. |
| `Unrelated` | The commits have no common ancestor. |

The inspector rejects shallow repositories and preserves
underlying Git errors.

## Requirements

- Go 1.27.5 or later.
- Git available on the system PATH.
- Git subtree support for package extraction.

The project uses the Go standard library and invokes the installed
Git executable.

No third-party Go dependencies are required.

## Getting started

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

The compiled CLI writes help to standard output and exits
with code 0.

Missing or unsupported arguments print usage to standard error
and exit with code 2.

## Development

Format, build and validate the project:

```sh
go fmt ./...
go build ./...
go test -count=1 -shuffle=on -cover -timeout 60s ./...
go vet ./...
git diff --check
```

### Git tests

```sh
go test -count=1 -v -timeout 60s ./internal/git
```

### Distribution tests

```sh
go test -count=1 -v -timeout 60s ./internal/distribution
```

### Shared fixture coverage

```sh
go test -count=1 -shuffle=on -timeout 60s '-coverpkg=./internal/testutil' ./internal/git ./internal/distribution
```

### Package documentation

```sh
go doc ./internal/git.Repository
go doc ./internal/distribution.Inspector
go doc ./internal/distribution.Status
```

## Testing strategy

The project combines unit tests with integration tests using
temporary Git repositories.

Unit tests verify synchronization rules and error propagation
through repository stubs.

Integration tests verify the behavior of the concrete Git
implementation using isolated repositories.

Temporary repositories are automatically cleaned up by the
Go testing framework.

A timeout test opens a local TCP listener to simulate an
unresponsive Git server without contacting GitHub.

Continuous integration runs on Windows and Ubuntu.

## Architecture

| Package | Responsibility |
|---|---|
| `cmd/nomadrelay-dist` | CLI entry point and argument handling. |
| `internal/git` | Git execution, revision resolution, extraction and caching. |
| `internal/distribution` | Package synchronization rules and inspection. |
| `internal/testutil` | Shared Git test helpers. |

The distribution package defines its own repository contract.

The Git package provides the concrete implementation without
depending on the distribution package.

## Planned work

- Optimize cold-cache subtree extraction.
- Inspect remote distributions using isolated temporary references.
- Introduce package configuration.
- Implement the distribution status command.
- Prepare package distributions.
- Evaluate integration with the NomadRelay monorepo.

## Documentation

- [Subtree extraction cache](docs/subtree-cache.md)
- [Distribution comparison](docs/distribution-comparison.md)