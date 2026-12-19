# Distribution comparison

NomadRelay Dist compares an extracted package commit with its
distribution commit to determine their synchronization status.

The comparison relies on Git commit ancestry and tree identity.
It operates entirely on objects available in the local repository.

## Objectives

- Determine whether a package distribution is up to date.
- Detect changes available for distribution.
- Detect independent changes in the distribution repository.
- Identify divergent and unrelated histories.
- Reject incomplete Git histories.
- Preserve underlying Git errors.
- Avoid unnecessary Git operations.

## Architecture

The comparison implementation separates distribution rules from
Git infrastructure.

### Distribution layer

The `internal/distribution` package defines:

- `Status` and its synchronization states.
- `Repository`, the repository contract required by the inspector.
- `Inspector`, which implements the comparison rules.
- Distribution-specific errors.

### Git layer

The `internal/git` package provides the concrete implementation
of the repository contract.

It handles:

- Git command execution.
- Revision resolution.
- Shallow repository detection.
- Merge base resolution.
- Tree resolution.
- Git error preservation.

The distribution package depends on its own repository interface,
allowing the comparison rules to be tested independently of Git.

## Synchronization statuses

| Status | Meaning |
|---|---|
| `Unknown` | The comparison could not determine a valid status. |
| `UpToDate` | The commits are identical or share history and have identical trees. |
| `UpdateAvailable` | The distribution commit is an ancestor of the extracted commit and their trees differ. |
| `DistributionAhead` | The extracted commit is an ancestor of the distribution commit and their trees differ. |
| `Diverged` | Both commits share history, neither is an ancestor of the other, and their trees differ. |
| `Unrelated` | The commits have no common ancestor. |

`Unknown` is the zero value of `Status`.

## Comparison workflow

The inspector performs the following operations in order:

1. Check whether the repository is shallow.
2. Resolve the extracted revision to a commit identifier.
3. Resolve the distribution revision to a commit identifier.
4. Compare the resolved commit identifiers.
5. Determine whether a common ancestor exists.
6. Resolve and compare both commit trees.
7. Determine the synchronization direction using the merge base.

The comparison stops as soon as a status or error can be returned.

### Decision diagram

```mermaid
flowchart TD
    A[Start inspection] --> B{Shallow repository?}
    B -->|Yes| C[Unknown with error]
    B -->|No| D[Resolve both revisions]
    D --> E{Identical commits?}
    E -->|Yes| F[UpToDate]
    E -->|No| G[Resolve merge base]
    G --> H{Common ancestor?}
    H -->|No| I[Unrelated]
    H -->|Yes| J[Resolve both trees]
    J --> K{Identical trees?}
    K -->|Yes| F
    K -->|No| L{Merge base equals distribution?}
    L -->|Yes| M[UpdateAvailable]
    L -->|No| N{Merge base equals extracted commit?}
    N -->|Yes| O[DistributionAhead]
    N -->|No| P[Diverged]
```

Any repository operation that returns an error immediately
terminates the inspection with `Unknown` and the original error.

## Revision resolution

Each input revision is resolved once before comparing commits.

Subsequent operations use the resolved commit identifiers.

This prevents later changes to branch references from affecting
the remaining comparison operations.

The two revisions are resolved sequentially and do not constitute
an atomic snapshot of both references.

## Commit identity and tree identity

A Git commit contains metadata, parent references and a tree
identifier.

Two different commits can reference the same tree.

For package distribution, identical trees represent identical
tracked contents, including file modes and Git object references.

Commits with identical trees are considered up to date when they
share a common history.

This allows the inspector to recognize equivalent package contents
despite differences in commit history.

## History compatibility

A common ancestor must exist before tree equality can establish
that two distinct commits are up to date.

Independent histories remain unrelated even when their trees
are identical.

This prevents independently initialized repositories from being
classified as synchronized solely because their contents match.

## Merge base reuse

The inspector reuses the merge base to determine synchronization
direction.

Given an extracted commit `E`, a distribution commit `D` and
a merge base `B`, the following rules apply after confirming
that the trees differ:

| Condition | Status |
|---|---|
| `B == D` | `UpdateAvailable` |
| `B == E` | `DistributionAhead` |
| Otherwise | `Diverged` |

This avoids two additional ancestry checks through
`IsAncestor()`.

`IsAncestor()` remains available as an independent Git operation.

## Shallow repositories

Shallow repositories contain incomplete commit histories.

Missing ancestors can prevent Git from identifying relationships
between commits correctly.

The inspector rejects shallow repositories before resolving
either revision.

The returned values are:

- `Unknown`
- `ErrShallowRepository`

This rule also applies when both input revisions are identical.

## Error handling

The inspector preserves errors returned by repository operations.

Callers can use `errors.Is` and `errors.As` to inspect the
underlying error chain.

This includes:

- Invalid revisions.
- Git command failures.
- Context cancellation.
- Deadline expiration.
- Repository inspection failures.

A missing common ancestor is a valid comparison result and
returns `Unrelated` without an error.

## Git operations

The inspector minimizes repository operations through early
returns and merge base reuse.

| Scenario | Git commands |
|---|---:|
| Shallow repository | 1 |
| Identical commits | 3 |
| Unrelated histories | 4 |
| Identical trees with shared history | 6 |
| Update available | 6 |
| Distribution ahead | 6 |
| Diverged histories | 6 |

These counts describe the current Git implementation for
successful repository operations, including the shallow
repository check.

## Testing strategy

### Unit tests

Unit tests use a repository stub to verify comparison rules,
error propagation and operation ordering independently of Git.

### Integration tests

Integration tests use isolated temporary Git repositories and
the concrete `git.Repository` implementation.

The integration suite covers:

- Identical commits.
- Identical trees with shared history.
- Available updates.
- Distributions ahead of extracted packages.
- Divergent histories.
- Unrelated histories.
- Unrelated histories with identical trees.
- Shallow repositories.
- Invalid revisions.
- Preservation of underlying Git command errors.

Fixtures use temporary directories managed by the Go testing
framework.

Tests can execute concurrently without sharing repository state.

## Scope

The inspector performs a read-only comparison of existing
Git objects.

Remote fetching, temporary reference management, package
configuration, distribution preparation and publication are
outside its responsibilities.