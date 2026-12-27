# Changelog

All notable changes to NomadeDist are documented in this file.

This project follows Semantic Versioning. During the alpha phase,
commands, configuration formats and output contracts may change.

## [Unreleased]

## [0.1.0-alpha.4] - 2026-12-27

This alpha adds a first-publication workflow for empty repositories
and makes package status easier to inspect in the terminal.

- Refresh interactive output for `doctor`, `list`, `status` and `status --all`
  with tables, status indicators and timing summaries.
- Add `--json --pretty` for indented JSON. Supported terminals can
  highlight pretty JSON. Redirected JSON contains no ANSI colors.
- Handle delayed Windows interrupts consistently during confirmation
  for `init`, `publish` and `review`.
- Document [security reporting](https://github.com/Lakamark/nomade-dist/security/policy)
  and configure weekly dependency checks for Go and GitHub Actions.

- Add [detailed help](docs/commands/README.md#built-in-help) for all eight
  commands with aligned options, examples and warnings. Both `-h` and
  `--help` work without a repository and produce plain text in pipes.
- Report empty remote repositories as `not initialized` in package and
  inventory status. Skip divergence counting until a remote commit exists.
- Add [initial distribution](docs/commands/README.md#initialize-an-empty-repository)
  with a dry run, explicit consent, a create-only lease and tip verification.
- Require Git to confirm new branch creation for initialization and review,
  including when another publisher has already pushed the same commit.

## [0.1.0-alpha.3] - 2026-12-22

This release adds a [pull request workflow](docs/review.md) for
protected distribution branches. NomadeDist creates and verifies
a separate branch. Open the pull request on your hosting service
and use a merge commit to preserve the extracted history.

### Added

- Preview and create pull request branches with `nomade-dist review`.
- Preserve extracted commits and the current distribution tip across
  successive merges when the remote tree matches the unique merge base.
- Reject independent remote content changes and occupied review branches.
  Direct publication still requires a prepared fast-forward.

## [0.1.0-alpha.2] - 2026-12-22

This release improves network reliability, command-line diagnostics
and recovery from interrupted or uncertain publication operations.

### Added

- Enforce a 30-second timeout for individual Git fetch operations,
  including remote verification after publication.
- Enforce a 120-second timeout for individual Git push operations.
- Report actionable diagnostics when network operations time out.
- Distinguish uncertain publication outcomes from successful pushes
  whose remote verification could not be completed.

### Changed

- Provide command-specific guidance when a package name is missing.
- Report unknown commands and options with relevant help instructions.
- Explain conflicting, duplicate and unsupported command-line options.
- Report matching existing preparations with explicit instructions
  for discarding them before preparing another update.
- Restrict the display of unrecognized command and option arguments
  to reduce accidental disclosure of sensitive values and terminal
  control sequences.

### Fixed

- Prevent silent remote endpoints from blocking Git fetch and push
  operations indefinitely under normal cancellation conditions.
- Preserve actionable fetch timeout diagnostics during bulk
  inspection, including simultaneous temporary reference
  cleanup failures.

### Tests

- Add local network tests for operation timeouts, parent deadlines
  and explicit cancellation.
- Verify that a repository remains usable after a fetch timeout.
- Verify that uncertain publication outcomes preserve local
  preparation references and metadata.
- Verify that a successful push followed by a verification timeout
  preserves the preparation without automatically retrying the push.
- Extend regression coverage for command-line diagnostics,
  preparation conflicts and sensitive argument handling.

### Compatibility

Existing configuration files, preparation references and subtree
extraction caches remain compatible with v0.1.0-alpha.1.

### Safety

A network timeout during publication may leave the remote branch
in an uncertain state. Inspect the destination before retrying.

See [Publication and recovery](docs/publish.md#results-and-recovery)
for recovery instructions.

## [0.1.0-alpha.1] - 2026-12-21

First alpha release of NomadeDist, a standalone Git-based CLI for
managing and distributing packages from monorepos.

### Added

#### Package management

- Configure multiple packages through `nomade-dist.json`.
- Map package directories to independent Git repositories and branches.
- Extract committed package history using Git subtree.
- Support language-independent package distribution.
- Validate package configuration and destination conflicts.

#### Command-line interface

- `doctor` to inspect the local environment and configuration.
- `list` to display configured packages and preparation state.
- `status` to compare a package with its distribution.
- `status --all` to inspect multiple packages concurrently.
- `prepare` to create a local publication preparation.
- `publish --dry-run` to simulate publication without pushing.
- `publish` to publish and verify a prepared package.
- `discard` to remove a local preparation.
- `--version` to report the current build version.

#### Output and diagnostics

- Interactive terminal output with progress indicators.
- Plain text and JSON output modes.
- Verbose diagnostics and optional color suppression.
- Local and remote commit identifiers.
- Ahead and behind commit counts.
- Publication recovery diagnostics.

#### Publication safeguards

- Require explicit publication consent or the `--yes` option.
- Validate publication destinations and Git transport policies.
- Preserve prepared commits and destination metadata.
- Recheck package configuration and source history before publication.
- Reject conflicting or invalid preparation references.
- Verify the remote commit after publication.
- Preserve recovery information when publication cannot be verified.
- Protect sensitive Git diagnostics and remote credentials.

#### Performance and reliability

- Persistent subtree extraction cache with integrity validation.
- Atomic cache reference creation and conflict detection.
- Concurrent package inspection with bounded parallelism.
- Context cancellation and execution deadline handling.
- Windows Job Objects for Git process tree cancellation.
- Process-specific thread discovery on Windows AMD64.

#### Documentation

- Installation and getting started guides.
- Configuration and command references.
- PHP, TypeScript, Go and mixed-language monorepo examples.
- Architecture and troubleshooting documentation.
- Migration guide from NomadRelay Dist.
- Repository ownership and publication safety notice.
- MIT license.

### Requirements

- Git with `git subtree` support.
- A complete Git history for distribution inspection.
- Go 1.27.5 or later when building from source.

### Known limitations

- This release is intended for early evaluation.
- Publication requires an existing distribution branch.
- Publication is limited to eligible prepared updates.
- Git must be installed and available on PATH.
- Command-line and JSON output contracts may evolve before 1.0.0.

### Compatibility

Existing internal Git reference namespaces are preserved to maintain
compatibility with preparations and subtree caches created during
development.

### Safety

NomadeDist can modify local Git references and publish committed
history to remote repositories.

Review the [repository safety notice](DISCLAIMER.md) before use.
