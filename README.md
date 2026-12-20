# NomadeDist

NomadeDist is an experimental Go CLI for distributing packages from a Git
monorepo. It compares committed subdirectories with their distribution
repositories and can prepare and publish updates. The examples use the
[NomadRelay monorepo](https://github.com/Lakamark/nomad-relay).

## Upgrading from NomadRelay Dist

Rename `nomadrelay-dist.json` to `nomade-dist.json` in your monorepo.
Keep the existing contents. If both files exist, compare them first.
Update scripts to call `nomade-dist`. The Git namespace `refs/nomadrelay/`
is unchanged so existing preparations and cached splits remain available.

For example, run this command from the configured monorepo root with
the executable on your PATH.

```sh
nomade-dist status core
```

Example plain output when [NomadRelay Core](https://github.com/Lakamark/nomad-relay-core)
is synchronized with the committed contents of `packages/core`:

```text
core: up to date
```

The command inspects **committed history at HEAD**. Staged, unstaged
and untracked changes do not affect the extracted package. The command
does not publish changes or update the distribution branch.

## Getting started

### Requirements

- Go 1.27.5 or later to build the executable.
- Git on your PATH with `git subtree` support.
- A non-shallow source repository and access to the distribution branch.

The tool uses the Go standard library and the installed Git executable.
It has no third-party Go dependencies.

### Build the CLI

Clone the tool repository alongside your existing monorepo.

```sh
git clone https://github.com/Lakamark/nomade-dist.git
cd nomade-dist
go version
git --version
go build ./cmd/nomade-dist
```

The following examples assume that `nomade-dist` and `nomad-relay`
are sibling directories. Start in `nomade-dist` and follow the
instructions for your platform. Adjust the paths if your checkout differs.

### Linux

```sh
./nomade-dist --help
cd ../nomad-relay
cp -n ../nomade-dist/nomade-dist.example.json nomade-dist.json
```

Review the configuration, then run the command.

```sh
../nomade-dist/nomade-dist status core
echo "$?"
```

### Windows PowerShell

```powershell
.\nomade-dist.exe --help
Set-Location ..\nomad-relay
if (-not (Test-Path .\nomade-dist.json)) {
    Copy-Item ..\nomade-dist\nomade-dist.example.json .\nomade-dist.json
}
```

Review the configuration, then run the command.

```powershell
& ..\nomade-dist\nomade-dist.exe status core
$LASTEXITCODE
```

Both examples keep an existing configuration file. The executable reads
`nomade-dist.json` from the current working directory. It does not
search parent directories or the directory containing the executable.

## Package configuration

The [example configuration](nomade-dist.example.json) maps `core`
to a source directory and a destination repository and branch.

```json
{
  "packages": {
    "core": {
      "prefix": "packages/core",
      "remote": "https://github.com/Lakamark/nomad-relay-core.git",
      "branch": "main"
    }
  }
}
```

| Field | Meaning |
|---|---|
| `prefix` | Directory relative to the monorepo root. Use forward slashes on all platforms. |
| `remote` | Distribution repository URL or local path, subject to Git transport permissions. |
| `branch` | Destination branch name, such as `main`. |

Package identifiers start with a lowercase ASCII letter and may contain
lowercase letters, digits and single hyphens between segments. Examples
include `core` and `http-client-v2`.

Each package must have a unique combination of `remote` and `branch`.
Packages can share a source directory if their destinations differ.

The loader accepts one JSON document up to 1 MiB. It rejects duplicate
keys, unknown properties and incorrect property casing. It validates
all packages in lexicographic order before the CLI looks up the requested
identifier. An invalid entry can therefore prevent inspection of another
package.

Loading the configuration does not contact Git servers or verify that
the source directory exists. See [Package configuration](docs/package-configuration.md)
for validation rules and examples of `Load` and `Decode`.

## Commands

Use `nomade-dist --help` to list commands and append `--help` to
a command for its options. Start with these local checks:

```sh
nomade-dist doctor
nomade-dist list
```

`doctor` checks Git, subtree support, HEAD, repository history, package
configuration and cache reference visibility. It does not test network
access or remote permissions. `list` displays package identifiers, paths,
branches and preparation presence in alphabetical order. A pair marked
`yes` still needs validation before publication.

## Distribution status

```sh
nomade-dist status core
nomade-dist status --all
nomade-dist status --all --json
```

`--all` inspects up to four packages concurrently against one source
commit. Results are sorted by package name. A failed inspection returns
exit code 1 and keeps the other results. Use `--json` for an array of
records with `list`, `doctor` or `status --all`.

For `status core`, the CLI extracts the history of `packages/core` at
`HEAD`, fetches the configured distribution branch and compares the
two commits using ancestry and Git tree contents.

### Choose the output format

In an interactive Windows or Linux terminal, the CLI shows progress,
reports cache reuse and displays the two compared commits. For example:

```text
NomadeDist
  ✓ Configuration loaded
  ✓ Package resolved
  ✓ Package extracted from cache
  ✓ Distribution inspected
  ✓ Commits counted

  core  ↑ update available

  Source    packages/core
  Repo      github.com/Lakamark/nomad-relay-core.git
  Branch    main
  Local     a0eb46c    ahead 2
  Remote    56dc14f    behind 0

  Completed in 1.02s
```

Redirecting either stream selects plain output by default. Use
`--plain` for a single line or `--json` for structured results.
Use `--no-color` or set `NO_COLOR` to disable colors. Add `--verbose`
for commit IDs, cache reuse and counts on stderr.

```sh
nomade-dist status --help
nomade-dist status core --plain
nomade-dist status core --json
nomade-dist status core --no-color --verbose
```

### Reading the result

| Plain output | Meaning |
|---|---|
| `core: up to date` | The commits are identical, or they share history and have identical trees. |
| `core: update available` | The extracted package is ahead of the distribution and the trees differ. |
| `core: distribution ahead` | The distribution is ahead of the extracted package and the trees differ. |
| `core: diverged histories` | Both sides have commits since their common ancestor and the trees differ. |
| `core: unrelated histories` | The commits have no common ancestor, even if their trees match. |

**All five results return exit code 0.** In automation, check the output
to determine whether the package is up to date. The exit code tells you
whether inspection succeeded.

### Output and exit codes

| Code | Meaning | Output |
|---|---|---|
| `0` | Inspection succeeded or help was requested. | Status or usage on stdout. |
| `1` | Configuration, lookup, extraction, inspection or cleanup failed, or a deadline expired. | Diagnostic on stderr. |
| `2` | Missing, extra or unsupported arguments. | Usage on stderr. |
| `130` | The command handled an interruption. | `interrupted` on stderr, plus any independent cleanup failure. |

Use the compiled executable when checking exit codes. A command run
through `go run` can report the exit code of the Go tool itself.

### Interruption and cleanup

Press Ctrl+C to request cancellation. The CLI passes cancellation to
Git operations. If a fetch has started, the tool attempts to remove
its temporary reference using an independent five-second timeout.

An interrupted Git command normally reports only `interrupted`.
If cleanup also fails, the CLI prints the additional diagnostic.
A cleanup failure alone causes the inspection to fail.

See [Distribution status command](docs/status-command.md) for the
execution workflow, error examples and limitations.

## Prepare a local distribution

Run `nomade-dist prepare core` from the same configured monorepo.
This checks the current remote branch and pins an eligible extracted
commit at `refs/nomadrelay/prepared/core`. It never pushes, switches
branches or replaces an existing preparation.

```sh
nomade-dist prepare core --plain
git show --stat refs/nomadrelay/prepared/core
```

An up-to-date package needs no preparation. A distribution that is
ahead, diverged or unrelated stops preparation with exit code 1.
The five successful inspection results above apply to `status` only.
See [Local preparation](docs/prepare-command.md) for exit codes,
output formats and how to inspect or discard a preparation.

## Simulate publication

After preparing an update, check whether the same package can still
advance the configured remote branch.

```sh
nomade-dist publish core --dry-run
nomade-dist publish core --dry-run --json
```

The simulation checks the extracted commit, configuration fingerprint
and current remote tip. It never pushes or consumes the preparation.
It cannot establish write permission or predict server-side hook results.
The simulation cannot be combined with `--yes`.

See [Publication simulation](docs/publish-dry-run.md) for details.

## Publish a reviewed update

**This command writes to the distribution repository.** Check the
package, destination and commit IDs before typing `yes`.

```sh
nomade-dist publish core
```

For unattended publication, `--yes` explicitly authorizes the push.
The CLI checks ancestry, requires the exact prepared remote tip and
verifies the new tip before deleting the local preparation.
If interrupted, inspect both repositories before attempting recovery.

See [Publication and recovery](docs/publish.md).

## Discard a local preparation

After reviewing the local preparation, run `nomade-dist discard core`
to remove the prepared commit reference and its metadata together.
This takes effect immediately. It does not require a configuration file,
contact the distribution repository or change the checkout.

See [Discard a reviewed preparation](docs/prepare-command.md#discard-a-reviewed-preparation)
for failure cases and recovery.

## Git behavior

### Package extraction and caching

The tool uses `git subtree split` to preserve package history and
verifies the extracted tree against the source subtree. It stores
validated results in local Git references under
`refs/nomadrelay/cache/subtree/` for reuse across runs.

The cache supports atomic writes and concurrent access. Cold-cache
extraction reuses resolved commits. See the
[Subtree extraction cache](docs/subtree-cache.md) for integrity checks
and benchmarks.

### Local and remote inspection

The internal inspector can compare an extracted commit with a local
revision or a remote branch. Both modes use the same
[distribution comparison rules](docs/distribution-comparison.md).
The CLI uses remote inspection. The internal `Unknown` value does not
represent a successful CLI result.

Remote inspection fetches into an isolated reference under
`refs/nomadrelay/fetch/`. It requires no permanent remote configuration
and preserves the current branch, working tree, existing tags and
`FETCH_HEAD`. Fetched objects may remain in the local object database
after reference cleanup.

The result reflects the branch state observed during the fetch.
The command does not merge, rebase or push commits.

HTTPS, SSH and local file transport are subject to Git configuration
and inherited environment permissions. See
[Remote distribution inspection](docs/remote-inspection.md) and
[Git transport policy](docs/git-transport.md).

## Architecture

| Package | Responsibility |
|---|---|
| `cmd/nomade-dist` | Parse arguments, handle signals, coordinate inspection and report results. |
| `internal/config` | Read JSON, validate configuration and look up packages. |
| `internal/distribution` | Define packages, compare histories and inspect distributions. |
| `internal/git` | Execute Git commands, resolve revisions, extract and cache subtrees, fetch branches and clean up references. |
| `internal/testutil` | Provide shared Git fixtures and test helpers. |

The configuration loader builds package definitions through
`distribution.NewPackage`. The distribution inspector defines its
repository interface. The Git package implements that interface
without importing the distribution package.

Git errors preserve command diagnostics and underlying errors.
Typed cleanup errors let the CLI distinguish a failed cleanup from
cancellation of the original operation.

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

### CLI tests

The integration tests use separate temporary repositories and pass
each working directory explicitly. To run up to four parallel tests
within the CLI package, use the following command.

```sh
go test -count=1 -parallel 4 -shuffle=on -cover -timeout 60s ./cmd/nomade-dist
```

To focus on status behavior or context error reporting, run either
of these commands.

```sh
go test -count=1 -v -parallel 4 -timeout 60s -run '^TestRunStatus' ./cmd/nomade-dist
go test -count=1 -v -timeout 15s -run '^TestReportContextError' ./cmd/nomade-dist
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
go test -count=1 -shuffle=on -timeout 180s '-coverpkg=./internal/testutil' ./cmd/nomade-dist ./internal/git ./internal/distribution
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
fetching and all five CLI status results using isolated local repositories.
Cancellation and deadline tests use a local TCP listener to simulate an
unresponsive endpoint without relying on external Git hosting services.

GitHub Actions runs continuous integration on Windows and Ubuntu.

## Planned work

- Evaluate integration with the NomadRelay monorepo.

## Documentation

| Document | Description |
|---|---|
| [Publication and recovery](docs/publish.md) | Confirmation, branch protection, verification and cleanup. |
| [Publication simulation](docs/publish-dry-run.md) | Snapshot checks, expected output and limitations. |
| [Local preparation](docs/prepare-command.md) | Eligibility, create-only references and review. |
| [Distribution status command](docs/status-command.md) | Usage, output, exit codes, interruption and troubleshooting. |
| [Package configuration](docs/package-configuration.md) | JSON format, validation and loading examples. |
| [Subtree extraction cache](docs/subtree-cache.md) | Cache architecture, integrity and benchmarks. |
| [Distribution comparison](docs/distribution-comparison.md) | Ancestry, tree comparison and synchronization rules. |
| [Remote distribution inspection](docs/remote-inspection.md) | Fetching, reference isolation and cleanup. |
| [Git transport policy](docs/git-transport.md) | Protocol restrictions, configuration and security boundaries. |
