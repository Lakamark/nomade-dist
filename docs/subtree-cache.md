# Subtree extraction cache

NomadRelay Dist provides a persistent cache for Git subtree
extractions to reduce the cost of repeated distribution operations.

The cache is stored inside the local Git repository and persists
across command executions.

## Objectives

- Avoid repeating expensive subtree extractions.
- Preserve reproducible extraction results.
- Isolate cached results between packages and revisions.
- Support concurrent writers.
- Detect inconsistent cached trees.
- Preserve repository branches and working directory state.

## Extraction workflow

The `SplitSubtreeCached` method performs the following operations.

1. Validate the revision and package prefix.
2. Reject repositories with shallow history.
3. Resolve the revision to an immutable commit identifier.
4. Look up the corresponding cache reference.
5. Validate and return the cached commit when available.
6. Extract the subtree when the reference is missing.
7. Validate the extracted tree against the source directory.
8. Atomically create the cache reference.
9. Return the extracted commit identifier.

The original `SplitSubtree` method remains available for
uncached extraction.

## Cache identity

Each cache entry is identified by two inputs.

- The resolved source commit identifier.
- The package directory prefix.

The cache key is computed using SHA-256 with a null byte
separating both inputs.

```text
SHA256(sourceCommit + "\x00" + prefix)
```

The resulting digest is encoded as a lowercase hexadecimal string.

Symbolic revisions such as `HEAD` are resolved before computing
the cache key.

Consequently, moving `HEAD` to another commit produces a new cache
key, even when the package contents remain unchanged.

## Reference namespace

Cache entries use a dedicated, versioned Git reference namespace.

```text
refs/nomadrelay/cache/subtree/v1/<key>
```

Each reference points to an extracted commit.

The namespace is separate from local branches, remote-tracking
branches and tags.

The version identifier allows future changes to the cache format
without reusing incompatible entries.

## Cache integrity

Cached commits are validated before being returned.

The validation compares the following Git tree identifiers.

- The source directory tree at the resolved revision.
- The root tree of the extracted commit.

A mismatch returns `ErrSubtreeCacheMismatch`.

Inconsistent entries are preserved for investigation.

Tree equality verifies the extracted contents. It does not
independently establish the authenticity or ancestry of the
cached commit history.

Shallow repositories are rejected even when a matching cache
entry exists.

## Atomic writes

Cache references are created using `git update-ref` with an
empty expected previous object identifier.

This ensures that an existing reference cannot be overwritten
by a competing writer.

The following rules apply.

| Situation | Behavior |
|---|---|
| Missing reference | Create the reference |
| Existing identical commit | Accept the existing entry |
| Existing different commit | Preserve the entry and return an error |
| Cancelled operation | Return the execution error |

Concurrent operations may perform the same extraction before
one of them successfully creates the reference.

## Invalidation

Cache invalidation follows the source commit identity.

| Change | Result |
|---|---|
| Same revision and prefix | Reuse the validated entry |
| Different source commit | Compute a new cache key |
| Different package prefix | Compute a new cache key |
| Different cache namespace version | Use a separate namespace |
| Missing reference | Perform a new extraction |
| Mismatched tree | Return an integrity error |

Previous entries remain available for historical revisions.

## Inspection and maintenance

List local subtree cache references.

```sh
git for-each-ref refs/nomadrelay/cache/subtree/
```

Display cached commit identifiers and reference names.

```sh
git for-each-ref --format="%(objectname) %(refname)" refs/nomadrelay/cache/subtree/
```

Remove an individual cache entry after inspecting its current
commit identifier.

```sh
git update-ref --no-deref -d <reference> <expected-commit>
```

Removing a cache reference causes the next corresponding
extraction to rebuild the entry.

Cache references keep extracted commits reachable by Git garbage
collection. Automatic eviction is not currently implemented.

Cache references are intended for local use. Repository mirroring
and explicit reference publication should account for this
namespace.

## Benchmarks

The following measurements were collected using the
NomadRelay monorepo and its Core package.

### Environment

| Component | Configuration |
|---|---|
| Operating system | Windows amd64 |
| Processor | Intel Core i7-10700F |
| Memory | 32 GB |
| Go | 1.27.5 |
| Git | 2.56.1.windows.2 |
| Repository history | 150 commits |
| Package prefix | `packages/core` |

### Results

| Operation | Duration |
|---|---:|
| Uncached extraction | 17.786 s |
| Cold cache | 17.700 s |
| Warm cache, minimum | 323.78 ms |
| Warm cache, median | 333.53 ms |
| Warm cache, mean | 367.37 ms |
| Warm cache, maximum | 465.97 ms |

The five repeated warm-cache measurements produced an average
speedup of approximately 48 times compared with the recorded
uncached extraction.

An earlier warm-cache measurement took 579.11 ms.

These results are specific to the measured environment and
repository history. They do not constitute a performance guarantee.

### Running benchmarks

Configure the following environment variables.

| Variable | Description |
|---|---|
| `NOMADRELAY_BENCH_REPOSITORY` | Local monorepo directory |
| `NOMADRELAY_BENCH_REVISION` | Source commit identifier |
| `NOMADRELAY_BENCH_EXPECTED` | Expected extracted commit identifier |

Run the uncached benchmark.

```sh
go test -run '^$' -bench '^BenchmarkRepositorySplitSubtree$' -benchtime=1x -benchmem -timeout 3m ./internal/git
```

Run the cached benchmark.

```sh
go test -run '^$' -bench '^BenchmarkRepositorySplitSubtreeCached$' -benchtime=1x -benchmem -timeout 3m ./internal/git
```

Repeat the cached benchmark five times after populating the cache.

```sh
go test -run '^$' -bench '^BenchmarkRepositorySplitSubtreeCached$' -benchtime=1x -count=5 -benchmem -timeout 3m ./internal/git
```

Both benchmarks verify the resulting commit identifier against
the expected extraction.

Go allocation statistics exclude memory allocated by external
Git processes.

## Limitations

- Initial extraction still requires Git subtree processing.
- Changes outside a package currently produce a new cache key
  when the source commit changes.
- Cache entries have no automatic expiration policy.
- Concurrent cache misses may perform redundant extractions.
- Cached operations still require several Git subprocesses.
- Cache integrity validation checks tree contents rather than
  complete historical provenance.