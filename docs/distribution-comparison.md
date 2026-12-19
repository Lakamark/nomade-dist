# Distribution comparison

NomadRelay Dist determines whether an extracted package and its
distribution are synchronized by comparing Git commit ancestry
and tree identity.

The comparison supports both local and remote distributions
through a shared set of synchronization rules.

## Architecture

The implementation separates synchronization rules from Git
infrastructure.

| Component | Responsibility |
|---|---|
| `distribution.Status` | Represent synchronization states. |
| `distribution.Inspector` | Coordinate inspections and apply synchronization rules. |
| `distribution.Repository` | Define the repository operations required by the inspector. |
| `git.Repository` | Execute Git operations and preserve underlying errors. |

The distribution package depends on its own repository interface,
allowing synchronization rules to be tested independently of Git.

## Inspection modes

### Local inspection

`Inspector.Inspect()` compares two revisions available in the
local repository.

```go
status, err := inspector.Inspect(
    ctx,
    extractedCommit,
    distributionCommit,
)
```

Both revisions are resolved to commit identifiers before
comparison.

### Remote inspection

`Inspector.InspectRemote()` compares an extracted revision with
a branch from a remote repository.

```go
status, err := inspector.InspectRemote(
    ctx,
    extractedCommit,
    remote,
    branch,
)
```

The inspector resolves the extracted revision before fetching
the remote branch, avoiding unnecessary remote operations when
the local revision is invalid.

The fetched commit identifier is used directly during comparison.

See [Remote distribution inspection](remote-inspection.md) for
fetch isolation, temporary references and cleanup.

## Synchronization statuses

The `Status` type defines six synchronization states.

| Status | Meaning |
|---|---|
| `Unknown` | The inspection could not determine a valid status. |
| `UpToDate` | The commits are identical or share history and have identical trees. |
| `UpdateAvailable` | The distribution is an ancestor of the extracted commit and their trees differ. |
| `DistributionAhead` | The extracted commit is an ancestor of the distribution and their trees differ. |
| `Diverged` | Both commits share history, neither is an ancestor of the other, and their trees differ. |
| `Unrelated` | The commits have no common ancestor. |

`Unknown` is the zero value of `Status`.

## Comparison workflow

Both inspection modes reject shallow local repositories and
obtain resolved commit identifiers before delegating to
`compareResolvedCommits()`.

The comparison stops as soon as a synchronization status can
be determined.

```mermaid
flowchart TD
    A[Resolved commits] --> B{Identical commits?}

    B -->|Yes| C[UpToDate]
    B -->|No| D[Resolve merge base]

    D --> E{Common ancestor?}
    E -->|No| F[Unrelated]
    E -->|Yes| G[Compare commit trees]

    G --> H{Identical trees?}
    H -->|Yes| C
    H -->|No| I{Merge base equals distribution?}

    I -->|Yes| J[UpdateAvailable]
    I -->|No| K{Merge base equals extraction?}

    K -->|Yes| L[DistributionAhead]
    K -->|No| M[Diverged]
```

Any repository operation that fails terminates the inspection
with `Unknown` and the underlying error.

## Commit identity and history compatibility

Different Git commits can reference the same tree.

This can occur when commits differ in metadata, messages or
parent history while representing identical tracked contents.

For distribution purposes, identical trees represent equivalent
package contents, including file modes and Git object references.

However, distinct commits must share a common ancestor before
tree equality can establish synchronization.

| Same commit | Common history | Same tree | Status |
|---|---|---|---|
| Yes | Yes | Yes | `UpToDate` |
| No | Yes | Yes | `UpToDate` |
| No | No | Yes | `Unrelated` |
| No | No | No | `Unrelated` |

Checking history compatibility before tree equality prevents
independently initialized repositories from being classified
as synchronized solely because their contents match.

## Determining synchronization direction

When two commits share history but reference different trees,
the inspector reuses the merge base to determine synchronization
direction.

Given an extracted commit `E`, a distribution commit `D` and
a merge base `B`:

| Condition | Status |
|---|---|
| `B == D` | `UpdateAvailable` |
| `B == E` | `DistributionAhead` |
| Otherwise | `Diverged` |

This avoids two additional ancestry checks through
`IsAncestor()`.

## Revision consistency

Each input revision is resolved once.

Subsequent comparison operations use commit identifiers,
preventing later reference changes from affecting the remaining
comparison operations.

The commits are obtained sequentially. Their resolution does
not provide an atomic snapshot of both references.

## Shallow repositories

Incomplete Git history can prevent reliable ancestry detection.

Both inspection modes reject shallow local repositories before
resolving the extracted revision or fetching a remote branch.

The inspector returns `Unknown` and `ErrShallowRepository`,
including when the input revisions would otherwise resolve to
identical commits.

## Error handling

Repository errors are propagated to the caller.

Callers can inspect underlying errors through `errors.Is()`
and `errors.As()`, including Git command failures, invalid
revisions, cancellation and deadline expiration.

A missing common ancestor is a valid comparison result.
The inspector returns `Unrelated` without an error.

## Performance

Early returns, resolved commit identifiers and merge base reuse
reduce the number of Git commands required during comparison.

The following counts apply to local inspection through
`Inspect()`.

| Scenario | Git commands |
|---|---:|
| Shallow repository | 1 |
| Identical commits | 3 |
| Unrelated histories | 4 |
| Identical trees with shared history | 6 |
| Update available | 6 |
| Distribution ahead | 6 |
| Diverged histories | 6 |

These counts include the shallow repository check and assume
successful Git operations.

Remote inspection requires additional Git operations for
branch validation, transport configuration, fetching and
temporary reference management.

## Testing strategy

Unit tests use repository stubs to verify synchronization
rules, operation ordering and error propagation.

Integration tests use isolated temporary Git repositories to
exercise both inspection modes against the concrete Git
implementation.

The test suite covers all synchronization states, incomplete
histories, invalid revisions and underlying Git errors.

```shell
go test -count=1 -shuffle=on -cover -timeout 180s ./internal/distribution
```

## Related documentation

- [Remote distribution inspection](remote-inspection.md)
- [Git transport policy](git-transport.md)
- [Subtree cache](subtree-cache.md)