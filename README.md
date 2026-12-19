# NomadRelay Dist

NomadRelay Dist is an experimental Go tool for managing package
distribution from the [NomadRelay monorepo](https://github.com/Lakamark/nomad-relay)
while preserving Git history.

The project aims to provide reliable package extraction, integrity
verification and synchronization inspection through a standalone
executable.

The first distribution target is
[NomadRelay Core](https://github.com/Lakamark/nomad-relay-core),
extracted from `packages/core`.

## Current status

NomadRelay Dist is under active development.

The CLI currently supports `--help` and `-h`.

Package extraction, persistent caching and distribution inspection
are implemented in the internal Go packages. CLI integration is
still in development.

| Capability | Status |
|---|---|
| Git command execution | Implemented |
| Package extraction | Implemented |
| Extraction integrity verification | Implemented |
| Persistent subtree cache | Implemented |
| Local distribution inspection | Implemented |
| Remote distribution inspection | Implemented |
| Git transport restrictions | Implemented |
| Package configuration | Planned |
| Distribution status command | Planned |
| Distribution preparation | Planned |
| Distribution publication | Planned |

## Features

### Git infrastructure

- Context cancellation and execution deadlines.
- Structured errors preserving Git diagnostics and exit codes.
- Commit, tree and subtree resolution.
- Shallow repository detection.
- Commit ancestry and merge base resolution.

### Package extraction

- Package history preservation through `git subtree split`.
- Extracted tree integrity verification.
- Persistent caching through Git references.
- Atomic cache writes and concurrent cache access.
- Reuse of resolved commits during cold-cache extraction.

See [Subtree extraction cache](docs/subtree-cache.md) for
cache architecture, integrity checks and benchmark results.

### Distribution inspection

The distribution inspector compares an extracted package commit
with a local distribution revision or a remote distribution branch.

Both inspection modes share the same synchronization rules.

| Status | Meaning |
|---|---|
| `Unknown` | The inspection could not determine a valid status. |
| `UpToDate` | The commits are identical or share history and have identical trees. |
| `UpdateAvailable` | The extracted package is ahead and its contents differ. |
| `DistributionAhead` | The distribution is ahead and its contents differ. |
| `Diverged` | Both histories have diverged and their contents differ. |
| `Unrelated` | The commits have no common ancestor. |

The inspector rejects shallow local repositories and preserves
underlying Git errors.

See [Distribution comparison](docs/distribution-comparison.md)
for synchronization rules and comparison logic.

### Remote inspection

Remote inspection retrieves a distribution branch through an
isolated temporary Git reference.

- No permanent remote configuration required.
- Preservation of the current branch and working tree.
- Preservation of existing tags and `FETCH_HEAD`.
- Temporary reference cleanup after execution.
- Transport restrictions based on Git configuration and
  inherited environment permissions.
- Cancellation and deadline propagation.

Supported transports include HTTPS, SSH and local file transport,
subject to effective transport permissions.

See [Remote distribution inspection](docs/remote-inspection.md)
and [Git transport policy](docs/git-transport.md) for implementation
details and operational limitations.

## Requirements

- Go 1.27.5 or later.
- Git available on the system PATH.
- Git subtree support for package extraction.

The project uses the Go standard library and invokes the installed
Git executable.

No third-party Go dependencies are required.

## Getting started

Clone the repository and enter the project directory.

```sh
git clone https://github.com/Lakamark/nomad-relay-dist.git
cd nomad-relay-dist
```

Verify the development environment.

```sh
go version
git --version
```

Run the CLI.

```sh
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

### Build the executable

```sh
go build ./cmd/nomadrelay-dist
```

The generated executable is named `nomadrelay-dist` on Linux
and `nomadrelay-dist.exe` on Windows.

## Architecture

| Package | Responsibility |
|---|---|
| `cmd/nomadrelay-dist` | CLI entry point and argument handling. |
| `internal/git` | Git execution, extraction, caching and remote fetching. |
| `internal/distribution` | Synchronization rules and distribution inspection. |
| `internal/testutil` | Shared Git test fixtures and helpers. |

The distribution package defines its own repository interface.

The Git package implements this interface without depending
on the distribution package.

This separation allows synchronization rules to be tested
independently of Git infrastructure.

## Development

Format, build and validate the project.

```sh
go fmt ./...
go build ./...
go test -count=1 -shuffle=on -cover -timeout 180s ./...
go vet ./...
git diff --check
```

### Git tests

```sh
go test -count=1 -v -timeout 180s ./internal/git
```

### Distribution tests

```sh
go test -count=1 -v -timeout 180s ./internal/distribution
```

### Remote inspection tests

```sh
go test -count=1 -v -timeout 180s -run '^TestInspectorInspectRemote' ./internal/distribution
```

### Shared fixture coverage

```sh
go test -count=1 -shuffle=on -timeout 180s '-coverpkg=./internal/testutil' ./internal/git ./internal/distribution
```

### Package documentation

```sh
go doc ./internal/git.Repository
go doc ./internal/distribution.Inspector
go doc ./internal/distribution.Status
```

## Testing strategy

The project combines unit tests with integration tests using
isolated temporary Git repositories.

Unit tests verify synchronization rules, operation ordering
and error propagation through repository stubs.

Integration tests exercise Git operations, package extraction,
cache integrity, remote fetching and distribution inspection.

Remote inspection tests use local repositories without requiring
access to external Git hosting services.

Cancellation and deadline tests use a local TCP listener to
simulate an unresponsive remote endpoint.

Continuous integration runs on Windows and Ubuntu through
GitHub Actions.

## Planned work

- Introduce package configuration.
- Implement the distribution status command.
- Prepare package distributions.
- Publish package distributions.
- Evaluate integration with the NomadRelay monorepo.

## Documentation

| Document | Description |
|---|---|
| [Subtree extraction cache](docs/subtree-cache.md) | Cache architecture, integrity and benchmarks. |
| [Distribution comparison](docs/distribution-comparison.md) | Synchronization rules and comparison logic. |
| [Remote distribution inspection](docs/remote-inspection.md) | Remote fetching, reference isolation and cleanup. |
| [Git transport policy](docs/git-transport.md) | Protocol restrictions, configuration and security boundaries. |