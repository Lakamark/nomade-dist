# Changelog

All notable changes to NomadeDist are documented in this file.

This project follows Semantic Versioning. During the alpha phase,
commands, configuration formats and output contracts may change.

## [Unreleased]

## [0.1.0-alpha.1] - Unreleased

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