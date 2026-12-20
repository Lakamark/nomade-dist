# Package configuration

NomadRelay Dist uses a JSON configuration document to define
the packages distributed from a monorepo.

Each package associates a repository-relative source directory
with a destination Git repository and branch.

Configuration loading and validation are implemented in the
`internal/config` package using the Go standard library.

## Configuration example

The following configuration defines the distribution of
NomadRelay Core.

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

A complete example is available in
[nomadrelay-dist.example.json](../nomadrelay-dist.example.json).

The automated test suite loads this example to verify its
compatibility with the configuration implementation.

## Document structure

The configuration must contain a single JSON object with
a `packages` property.

| Property | Type | Required | Description |
|---|---|---|---|
| `packages` | Object | Yes | Package definitions indexed by identifier. |

At least one package must be defined.

Each package requires the following properties.

| Property | Type | Description |
|---|---|---|
| `prefix` | String | Repository-relative package directory. |
| `remote` | String | Destination Git repository. |
| `branch` | String | Destination branch name. |

All three properties are required and must contain
non-whitespace characters.

## Package identifiers

Package identifiers use lowercase kebab-case.

The supported format is defined by the following regular
expression.

```text
^[a-z][a-z0-9]*(-[a-z0-9]+)*$
```

Identifiers must begin with a lowercase ASCII letter.

Subsequent characters may contain lowercase ASCII letters,
digits and single hyphens separating non-empty segments.

| Identifier | Valid |
|---|---|
| `core` | Yes |
| `toolkit` | Yes |
| `user-profile` | Yes |
| `http-client-v2` | Yes |
| `core2` | Yes |
| `Core` | No |
| `user_profile` | No |
| `user.profile` | No |
| `2core` | No |
| `core--api` | No |
| `core-` | No |
| `packages/core` | No |

Package identifiers are independent of source directory names
and destination repository names.

## Package prefixes

A package prefix identifies a directory relative to the
monorepo root.

Prefixes use forward slashes on all supported platforms,
including Windows.

```text
packages/core
packages/toolkit
packages/http/client
```

The distribution layer validates prefixes using Git-style
paths and Go's `fs.ValidPath()`.

The following values are rejected.

- Empty or whitespace-only prefixes.
- Leading or trailing whitespace.
- Repository root references.
- Absolute paths.
- Windows drive prefixes.
- Backslash separators.
- Empty path components.
- Current and parent directory components.
- ASCII control characters.

| Prefix | Valid |
|---|---|
| `packages/core` | Yes |
| `packages/http/client` | Yes |
| `.` | No |
| `./packages/core` | No |
| `../core` | No |
| `packages/../core` | No |
| `packages//core` | No |
| `packages/core/` | No |
| `/packages/core` | No |
| `C:/packages/core` | No |
| `packages\core` | No |

Configuration validation does not access the filesystem to
verify that a package directory exists.

## Distribution destinations

A distribution destination is identified by the combination
of its `remote` and `branch` properties.

Each destination must be unique within a configuration.

| Remote | Branch | Allowed |
|---|---|---|
| Same | Same | No |
| Same | Different | Yes |
| Different | Same | Yes |
| Different | Different | Yes |

Multiple packages may share the same source prefix when
their destinations differ.

This allows a package to be distributed to multiple repositories.

```json
{
  "packages": {
    "core": {
      "prefix": "packages/core",
      "remote": "https://example.com/core.git",
      "branch": "main"
    },
    "core-mirror": {
      "prefix": "packages/core",
      "remote": "https://example.com/core-mirror.git",
      "branch": "main"
    }
  }
}
```

Destination comparisons use exact string equality.

The configuration loader does not normalize repository URLs,
resolve Git aliases or determine whether different addresses
refer to the same repository.

Git-specific remote validation, branch validation and transport
restrictions are enforced by the Git infrastructure during
fetch operations.

See [Git transport policy](git-transport.md).

## JSON validation

Configuration documents are decoded using `encoding/json`
with additional validation rules.

The loader rejects the following inputs.

- Empty documents.
- JSON null documents.
- Malformed JSON.
- Multiple JSON values.
- Unexpected trailing content.
- Unknown properties.
- Incorrect property casing.
- Duplicate object keys.
- Incompatible property types.
- Missing or empty package collections.

Trailing JSON whitespace is permitted within the document
size limit.

### Property names

Property names are case-sensitive.

Only the following property names are supported at their
respective levels.

| Object | Properties |
|---|---|
| Root | `packages` |
| Package definition | `prefix`, `remote`, `branch` |

For example, `Packages`, `Prefix` and `BRANCH` are rejected.

### Duplicate keys

Duplicate keys are rejected within each JSON object.

This applies to root properties, package identifiers and
individual package properties.

Keys are compared after JSON string decoding, including
Unicode escape sequences.

Different package definitions may reuse the same property
names.

## Configuration size

Configuration documents are limited to 1 MiB
(1,048,576 bytes).

The limit applies to the entire document, including whitespace.

The reader consumes at most one additional byte to distinguish
a document at the size limit from an oversized document.

| Document size | Result |
|---|---|
| 1,048,575 bytes | Within limit |
| 1,048,576 bytes | Within limit |
| 1,048,577 bytes | Rejected |

Oversized documents return `ErrConfigurationTooLarge`.

The size limit bounds the amount of input read before decoding.

## Loading configuration

The configuration package provides two loading functions.

| Function | Responsibility |
|---|---|
| `Load(path)` | Open and validate a configuration file. |
| `Decode(reader)` | Read and validate a configuration from an `io.Reader`. |

Both functions return a validated `*Config` or an error.

A failed operation returns a nil configuration.

### Loading from a file

```go
configuration, err := config.Load("nomadrelay-dist.json")
if err != nil {
    return err
}
```

The caller supplies the configuration file path.

`Load()` closes the file after reading and preserves underlying
filesystem and decoding errors.

### Loading from a reader

```go
configuration, err := config.Decode(reader)
if err != nil {
    return err
}
```

`Decode()` accepts any implementation of `io.Reader`.

The caller retains ownership of the reader.

## Package lookup

Packages are retrieved using their configuration identifiers.

```go
pkg, err := configuration.Package("core")
if err != nil {
    return err
}

prefix := pkg.Prefix()
remote := pkg.Remote()
branch := pkg.Branch()
```

Package definitions expose their properties through accessors.

An unknown identifier returns `ErrPackageNotFound`.

The configuration keeps its package map private.

## Validation workflow

Configuration processing follows a consistent sequence.

1. Read the document within the size limit.
2. Decode the JSON structure.
3. Reject additional JSON values.
4. Reject a null configuration.
5. Validate duplicate keys and property casing.
6. Verify that at least one package exists.
7. Sort package identifiers lexicographically.
8. Validate each identifier and construct its package.
9. Check destination uniqueness for each package.
10. Return the validated configuration.

Package validation stops at the first error.

Sorting identifiers ensures deterministic package validation
regardless of Go map iteration order.

## Error handling

The configuration package exposes sentinel errors that callers
can inspect using `errors.Is()`.

| Error | Meaning |
|---|---|
| `ErrEmptyConfiguration` | The document contains no JSON value. |
| `ErrNullConfiguration` | The document contains JSON null. |
| `ErrConfigurationTooLarge` | The document exceeds 1 MiB. |
| `ErrMultipleJSONValues` | Multiple JSON values were supplied. |
| `ErrDuplicateJSONKey` | An object contains a duplicate key. |
| `ErrInvalidPropertyCase` | A property uses incorrect casing. |
| `ErrNoPackages` | No packages are defined. |
| `ErrEmptyPackageName` | A package identifier is empty or whitespace-only. |
| `ErrInvalidPackageName` | A package identifier violates the naming rules. |
| `ErrDuplicatePackageDestination` | Multiple packages target the same destination. |
| `ErrPackageNotFound` | The requested package is undefined. |

The loader also preserves underlying errors from filesystem
operations, readers, JSON decoding and package validation.

Callers can inspect typed errors using `errors.As()`.

Package definition errors include the associated package name.

Duplicate destination errors identify both conflicting package
names without including the remote URL.

File decoding errors include the quoted configuration path.

## Testing

The configuration test suite covers document decoding,
package validation, destination uniqueness, file loading
and error preservation.

Run the configuration tests from the repository root.

```sh
go test -count=1 -shuffle=on -cover -timeout 30s ./internal/config
```

Validate the example configuration independently.

```sh
go test -count=1 -run '^TestExampleConfigurationIsValid$' ./internal/config
```

Configuration tests do not require network access or remote
Git repositories.

## Scope

The configuration package loads and validates package
distribution settings.

The configuration package does not perform the following
operations.

- Automatic configuration file discovery.
- Environment variable interpolation.
- Repository existence verification.
- Remote connectivity checks.
- Package extraction.
- Distribution inspection.
- Branch creation or publication.

The `status` command loads `nomadrelay-dist.json` from the
current working directory using `config.Load`.

The CLI then resolves the requested package and coordinates
package extraction and remote distribution inspection.

Run the command from the monorepo root. The CLI does not
search parent directories for a configuration file.

## Related documentation

- [Example configuration](../nomadrelay-dist.example.json)
- [Distribution status command](status-command.md)
- [Distribution comparison](distribution-comparison.md)
- [Remote distribution inspection](remote-inspection.md)
- [Git transport policy](git-transport.md)
- [Subtree extraction cache](subtree-cache.md)