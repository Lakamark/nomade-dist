# Command reference

| Command | Effect |
|---|---|
| `doctor` | Check the local environment. |
| `list` | Show configured packages and preparation presence. |
| `status <package>` or `status --all` | Fetch and compare. Local cache references may be created. |
| `init <package> --dry-run` | Preview the first distribution without pushing. |
| `init <package>` | Confirm, create and verify the initial branch. |
| `prepare <package>` | Check the destination and save an eligible update locally. |
| `publish <package> --dry-run` | Recheck the preparation without pushing. |
| `publish <package>` | Request confirmation and update the remote branch. |
| `review <package> --dry-run` | Check whether a separate review branch can be created. |
| `review <package>` | Confirm and push a [new review branch](../review.md) for a pull request. |
| `discard <package>` | Immediately remove a local preparation pair. |

The examples use the [NomadRelay Core mapping](../../nomade-dist.example.json).
Substitute your own package ID.

## Built-in help

Run `nomade-dist --help` for the command list. Use either `-h` or
`--help` directly after a command, without a package name or other flags.
These examples only display help. They work outside a repository and
do not load configuration, fetch, prepare, discard or push anything.

```sh
nomade-dist doctor -h
nomade-dist list --help
nomade-dist status --help
nomade-dist init --help
nomade-dist prepare --help
nomade-dist publish --help
nomade-dist review --help
nomade-dist discard --help
```

Each page includes usage, supported options and examples. Redirected
help is plain text. For example, `nomade-dist review --help > review.txt`
saves the instructions without creating a review branch.

The examples on these pages use `logger` as a sample package ID. Replace
it with your own ID before running an example. The examples illustrate
different operations and are not a script to run from top to bottom.

- Use `doctor` for local checks and `list` for preparation presence.
  Neither verifies remote access.
- Choose one package or `--all` for `status`. Both contact remote
  repositories and may populate the local extraction cache.
- Use `init` for the first branch in an empty repository. For an existing
  branch, `prepare` pins an eligible update locally and `publish` pushes it.
- Use `review` to push a separate branch without consuming a preparation.
  Open the pull request separately in the destination repository.
- `discard` removes local preparation references immediately, even if the
  configuration file is unavailable. It has no preview or confirmation.

For `init`, `publish` and `review`, start with `--dry-run` to preview
without pushing. Using `--yes` authorizes a real push without prompting.
The two flags are mutually exclusive.

## Output formats

Use the same output options with `doctor`, `list`, `status` (including
`--all`), `init`, `prepare`, `publish`, `review` and `discard`. Formatting changes
how a result is displayed. It does not simulate an operation or skip
confirmation.

| Goal | Options |
|---|---|
| Read text without interactive formatting | `--plain` |
| Send compact JSON to a script | `--json` |
| Inspect indented JSON in a terminal | `--json --pretty` |
| Copy indented JSON without terminal escape sequences | `--json --pretty --no-color` |

`--pretty` requires `--json`. Combining `--plain` and `--json` is also
invalid. Both mistakes return exit code `2`.

### JSON in a terminal

```sh
nomade-dist doctor --json --pretty
nomade-dist list --json --pretty --no-color
nomade-dist status --all --json --pretty
nomade-dist review core --dry-run --json --pretty
```

Pretty printing uses two spaces per level and keeps the same fields
and values as compact JSON. Neither JSON mode displays progress animations.

Only pretty JSON can include ANSI highlighting. Standard output must
be an ANSI-capable terminal. Redirecting only standard error leaves
highlighting available. Use `--no-color` to turn it off. A nonempty
`NO_COLOR` or `CI` variable, or `TERM=dumb`, also disables color.

### Files and pipelines

NomadeDist omits ANSI codes when standard output goes to a file or
pipe. Keep standard error separate so diagnostics stay out of the JSON.

Save a readable report in a POSIX shell.

```sh
nomade-dist doctor --json --pretty > doctor.json
```

In PowerShell, inspect failed checks and keep the CLI exit code.

```powershell
$report = nomade-dist doctor --json
$doctorExit = $LASTEXITCODE
$checks = ($report -join "`n") | ConvertFrom-Json
$checks | Where-Object { -not $_.ok }
```

Check the exit code even when the JSON parses successfully. For example,
`doctor` can return a complete report and exit with code `1` when a
configuration check fails.

## Argument diagnostics

NomadeDist provides specific diagnostics for common command-line
errors, including missing package names, unknown commands,
unknown options, conflicting options and unsupported options.

Invalid command-line arguments return exit code `2`.

Diagnostics are written to standard error. Unrecognized arguments
may be omitted from diagnostic messages to reduce accidental
disclosure of sensitive values and terminal control sequences.

Use `nomade-dist --help` to list available commands or
`nomade-dist <command> --help` for command-specific usage.

## Network timeouts

Git network operations use independent default timeouts.

| Operation | Default timeout |
|---|---:|
| Fetch a remote branch | 30 seconds |
| Push a prepared commit | 120 seconds |
| Fetch after publication | 30 seconds |
| Clean up temporary fetch references | 5 seconds |

These limits apply individually to each operation.
Local subtree extraction and interactive confirmation are
outside the dedicated network timeouts.

A network timeout returns exit code `1`.
A recognized user interruption returns exit code `130`.

A failed publication may have already updated the remote branch.
Always inspect the destination before retrying.

See [Remote inspection](../remote-inspection.md) and
[Publication recovery](../publish.md#results-and-recovery)
for details.

## Local checks

Start with these local checks:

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

With both streams connected to a supported interactive terminal,
`status core` clears successful progress messages and shows the final
package report. Add `--verbose` to keep completed steps and include
commit IDs, cache reuse and divergence counts on standard error.

Redirecting either stream disables the default rich text layout.
For structured reports, see [Output formats](#output-formats).

```sh
nomade-dist status core --plain
nomade-dist status core --json --pretty
nomade-dist status core --no-color --verbose
```

### Reading the result

| Plain output | Meaning |
|---|---|
| `core: not initialized` | The remote advertised no references. |
| `core: up to date` | The commits are identical, or they share history and have identical trees. |
| `core: update available` | The extracted package is ahead of the distribution and the trees differ. |
| `core: distribution ahead` | The distribution is ahead of the extracted package and the trees differ. |
| `core: diverged histories` | Both sides have commits since their common ancestor and the trees differ. |
| `core: unrelated histories` | The commits have no common ancestor, even if their trees match. |

**All six results return exit code 0.** In automation, check the output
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

See [Distribution status command](../status-command.md) for the
execution workflow, error examples and limitations.

## Initialize an empty repository

Use `init` once per new destination. Create an empty repository on the
hosting service first. Keep the source package in the monorepo. No nested
Git repository or local preparation is needed.

From the monorepo root, replace `core` with your configured package ID.

```sh
nomade-dist status core
nomade-dist init core --dry-run
nomade-dist init core --dry-run --json --pretty
```

A preview can populate the local extraction cache. It never pushes.
Review the configured URL, repository visibility, target branch and
package history, including deleted files and old secrets. The source is
the package history extracted from committed `HEAD`. A preview does not
reserve the branch or pin a later invocation to that commit.

To publish, run `nomade-dist init core`. Check the full commit ID in the
prompt and type `yes` to continue. For destinations without a printable
URL, check the mapping in `nomade-dist.json` directly. In automation,
`nomade-dist init core --yes --json` authorizes a real push without a
prompt. Do not combine `--yes` with `--dry-run`. There is no bulk init.

The CLI rechecks the source and configuration after consent. It refuses
destinations advertising any references, including tags. A create-only
lease protects the target if someone creates it after the last check.
Git cannot lock the entire repository during this operation. Other refs
may be hidden by the server or created concurrently. Coordinate with
other writers if repository-wide exclusivity is required.

A successful push is followed by a fetch that verifies the remote tip.
JSON previews include `"status": "not initialized"` and `"dry_run": true`.
Verified results include `"status": "initialized"`, `"published": true` and
matching `local_commit` and `remote_commit`. Run `nomade-dist status core`
to inspect the new distribution. Use the normal update workflow thereafter.

If the push is interrupted, verification fails or reporting fails, the
branch may already exist. Inspect the exact remote branch and compare
its full commit ID with the intended package commit before retrying.
Do not delete or force-update a branch to make initialization succeed.
If server rules prevent branch creation, ask the repository maintainer.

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

When an update is available and a matching preparation already
exists, NomadeDist reports an error and preserves the existing
preparation and metadata.

Review the prepared commit before deciding whether to publish
or discard it. Discarding a preparation requires an explicit
command.

See [Local preparation](../prepare-command.md) for exit codes,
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

See [Publication simulation](../publish-dry-run.md) for details.

## Publish a reviewed update

> [!WARNING]
> Verify ownership or explicit authorization for both repositories and
> permission to publish the extracted history to this branch. Check the
> destination visibility before pushing. See the [repository safety notice](../../DISCLAIMER.md).

**This command writes to the distribution repository.** Check the
package, destination and commit IDs before typing `yes`.

```sh
nomade-dist publish core
```

For unattended publication, `--yes` explicitly authorizes the push.
The CLI checks ancestry, requires the exact prepared remote tip and
verifies the new tip before deleting the local preparation.
If interrupted, inspect both repositories before attempting recovery.

If a push times out, the remote branch may already have been
updated. If remote verification times out after a successful
push, the resulting remote branch tip remains unconfirmed.

In both cases, NomadeDist retains the local preparation and
does not automatically retry the push.

Verify the remote commit and review the local preparation
before attempting recovery.

See [Publication and recovery](../publish.md).

## Discard a local preparation

After reviewing the local preparation, run `nomade-dist discard core`
to remove the prepared commit reference and its metadata together.
This takes effect immediately. It does not require a configuration file,
contact the distribution repository or change the checkout.

See [Discard a reviewed preparation](../prepare-command.md#discard-a-reviewed-preparation)
for failure cases and recovery.
