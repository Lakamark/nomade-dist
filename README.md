# NomadeDist

NomadeDist is a standalone Git-based CLI for managing and distributing packages from monorepos.

Each package maps one directory to a Git repository and branch. NomadeDist
extracts committed history, compares the result with the destination and
lets you review an update before pushing it. You can use it without
NomadRelay, PHP or a package manager.

> [!WARNING]
> **NomadeDist can modify local Git references and publish history to remote branches.**
> Before each operation, verify that you own each affected repository or have
> explicit permission from its owner for that action. Check the destination,
> branch, visibility and history before publishing. A working credential
> alone does not establish authorization.
>
> Read the [repository safety notice](DISCLAIMER.md) and the [MIT License](LICENSE).
> For suspected vulnerabilities, follow the [security policy](https://github.com/Lakamark/nomade-dist/security/policy).

## Development approach

NomadeDist started as a personal experiment to explore Go,
AI-assisted software development, and Git-based package
distribution in monorepos.

Artificial intelligence was used extensively throughout
the development process, including code generation,
architecture exploration, debugging, testing, and
documentation.

The project also serves as a learning experience and
an opportunity to evaluate the capabilities and limitations
of AI-assisted development.

As an experimental project, NomadeDist may contain bugs,
security vulnerabilities, and unexpected behavior.

Code review, testing, and real-world validation are ongoing.
Contributions, feedback, and independent security reviews
are welcome.

> AI helped me build NomadeDist. Understanding, testing, improving, and maintaining it is my responsibility.

## Built-in help

Use `nomade-dist --help` to list commands or `nomade-dist review -h`
to inspect one command before running it. All eight commands support
both help aliases, even outside a Git repository.
See [Built-in help](docs/commands/README.md#built-in-help) for examples.

## First inspection

[Install the CLI](docs/installation.md) and put it on your PATH.
In your monorepo root, create [nomade-dist.json](docs/configuration.md)
with your own directory, repository and target branch. Then run these
commands, replacing `logger` with your package ID.

```sh
nomade-dist doctor
nomade-dist list
nomade-dist status logger
```

These commands never push. Only committed content at `HEAD` participates
in the comparison. A successful inspection can still report divergence.

For a new, empty destination, run `nomade-dist init logger --dry-run`.
Check the repository, branch and extracted history before running
`nomade-dist init logger` to confirm the first push. Read the
[initialization guide](docs/commands/README.md#initialize-an-empty-repository)
for consent, concurrency and recovery details.

For a protected branch, preview a separate pull request branch with
`nomade-dist review logger --dry-run`. See the
[review workflow](docs/review.md) before pushing.

## JSON output

Use `--json` for scripts and add `--pretty` for two-space indentation.
On a compatible terminal, pretty JSON highlights keys and values.
Add `--no-color` to copy the report without ANSI escape sequences.

```sh
nomade-dist doctor --json --pretty
nomade-dist list --json --pretty --no-color
nomade-dist status logger --json
```

Files and pipes receive uncolored JSON. See [Output formats](docs/commands/README.md#output-formats)
for PowerShell examples, redirection and exit codes.

## Choose a guide

| Goal | Guide |
|---|---|
| Check a package for the first time | [Getting started](docs/getting-started.md) |
| Map directories to destinations | [Configuration](docs/configuration.md) |
| Inspect, initialize, prepare, publish, review or discard | [Command reference](docs/commands/README.md) |
| Use another monorepo | [PHP](docs/examples/php.md), [TypeScript](docs/examples/typescript.md), [Go](docs/examples/go.md) |
| Manage three languages with one JSON file | [Mixed monorepo example](docs/examples/mixed-monorepo.md) |
| Resolve unexpected results | [Troubleshooting](docs/troubleshooting.md) |
| Upgrade from NomadRelay Dist | [Migration](docs/migration.md) |
| Understand Git operations and Go packages | [Architecture](docs/architecture/README.md) |
| Review release history | [Changelog](CHANGELOG.md) |

[NomadRelay Core](nomade-dist.example.json) is a real configuration example.
Replace its destination before trying a publication in your own project.
NomadeDist updates Git branches. Registry releases and build artifacts
remain part of your project's release process.

## Development

Run these commands from the **nomade-dist repository root**.

### Full validation

```sh
go fmt ./...
go build ./...
go test -count=1 -shuffle=on -cover -timeout 180s ./...
go vet ./...
git diff --check
```

### Run Linux tests from Windows

Windows contributors can run the Linux test suite through WSL to
reduce the overhead of Git-intensive integration tests.

Requirements:

- Windows PowerShell 5.1 or later
- Go installed on Windows
- WSL with an x86-64 Ubuntu distribution
- Git installed inside Ubuntu

Go does not need to be installed inside WSL.

Run the complete test suite:

```powershell
.\scripts\test-linux.ps1
```

Run a specific package:

```powershell
.\scripts\test-linux.ps1 -Package ./internal/git
```

Run selected tests with verbose output:

```powershell
.\scripts\test-linux.ps1 `
    -Package ./internal/git `
    -Run '^TestPreparedTarget' `
    -Verbose
```

Repeat tests with randomized execution order:

```powershell
.\scripts\test-linux.ps1 -Count 3 -Shuffle
```

The script cross-compiles Linux test binaries on Windows, executes
them through WSL and removes temporary binaries after execution.

It preserves package working directories and restores the original
Go environment variables.

Use native Windows tests to validate Windows-specific behavior.
GitHub Actions continues to validate both Windows and Linux.

### CLI tests

The integration tests use separate temporary repositories and pass
each working directory explicitly. To run up to four parallel tests
within the CLI package, use the following command.

```sh
go test -count=1 -parallel 4 -shuffle=on -cover -timeout 180s ./internal/cli
```

To focus on status behavior or context error reporting, run either
of these commands.

```sh
go test -count=1 -v -parallel 4 -timeout 60s -run '^TestRunStatus' ./internal/cli
go test -count=1 -v -timeout 15s -run '^TestReportContextError' ./internal/cli
```

### Configuration tests

```sh
go test -count=1 -v -timeout 30s ./internal/config
go test -count=1 -v -timeout 15s -run '^TestExampleConfigurationIsValid$' ./internal/config
```

### Git and distribution tests

```sh
go test -count=1 -v -timeout 180s ./internal/git
go test -count=1 -v -timeout 180s ./internal/distribution
go test -count=1 -v -timeout 180s -run '^TestInspectorInspectRemote' ./internal/distribution
```

### Shared fixture coverage

```sh
go test -count=1 -shuffle=on -timeout 180s '-coverpkg=./internal/testutil' ./internal/cli ./internal/git ./internal/distribution
```

### Package documentation

```sh
go doc ./internal/config
go doc ./internal/config.Config
go doc ./internal/distribution.Package
go doc ./internal/git.Repository
go doc ./internal/distribution.Inspector
go doc ./internal/distribution.Status
```

### Testing strategy

Unit tests use repository stubs to verify synchronization rules,
operation ordering and error propagation. Configuration tests cover
JSON decoding, size limits, validation, destination conflicts and file
errors. The suite also loads the example configuration.

Integration tests exercise Git operations, cache integrity, remote
fetching and CLI status results using isolated local repositories.
Cancellation and deadline tests use a local TCP listener to simulate an
unresponsive endpoint without relying on external Git hosting services.

GitHub Actions runs continuous integration on Windows and Ubuntu.
