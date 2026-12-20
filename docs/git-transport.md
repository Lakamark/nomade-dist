# Git transport policy

NomadRelay Dist restricts the protocols available during remote
fetch and publication operations.

The effective permissions combine application-supported
protocols, Git configuration and inherited environment
restrictions.

Restrictions are applied to Git fetch and push processes without
modifying the parent process environment or persisting
configuration changes.

## Supported protocols

NomadRelay Dist defines the following default transport policies.

| Protocol | Default policy | Usage |
|---|---|---|
| `https` | `always` | HTTPS repositories |
| `ssh` | `always` | SSH repositories |
| `file` | `user` | Local repositories and file URLs |

Git configuration and inherited environment variables cannot
extend this list of supported protocols.

## Argument validation

### Remote

The repository rejects:

- Empty or whitespace-only values.
- Leading or trailing whitespace.
- Leading hyphens.
- ASCII control characters.
- Unsupported explicit URL schemes.

Explicit URL schemes are matched case-insensitively.

Local paths and SSH-style repository addresses remain subject
to effective transport restrictions.

### Branch

The repository expects a branch name relative to `refs/heads/`.

| Input | Accepted |
|---|---|
| `main` | Yes |
| `feature/example` | Yes |
| `release/1.0` | Yes |
| `refs/heads/main` | No |
| `refs/tags/v1.0.0` | No |
| `--verbose` | No |
| `feature/../main` | No |

Empty names, embedded null bytes, leading hyphens and fully
qualified references are rejected.

Additional reference naming rules are validated through
`git check-ref-format`.

The repository constructs the source reference internally.

## Git configuration

Before fetching, the repository reads the following
configuration keys through `git config`:

- `protocol.allow`
- `protocol.https.allow`
- `protocol.ssh.allow`
- `protocol.file.allow`

When a configuration key appears multiple times, the last
returned value is used.

Missing configuration entries fall back to the applicable
default policy. Configuration lookup failures are propagated
to the caller.

### Policy precedence

For each supported transport, the first configured policy
takes precedence in the following order:

1. Protocol-specific policy (`protocol.<name>.allow`).
2. General transport policy (`protocol.allow`).
3. Application default policy.

| Policy | Behavior |
|---|---|
| `always` | Permit the transport subject to inherited restrictions. |
| `never` | Deny the transport. |
| `user` | Require user-origin access. |
| Empty or unknown | Deny the transport. |

Policy values are evaluated case-insensitively.

For example, the following configuration permits only HTTPS
when no additional environment restrictions apply.

```ini
[protocol]
    allow = never

[protocol "https"]
    allow = always
```

## Environment restrictions

### GIT_ALLOW_PROTOCOL

NomadRelay Dist intersects the inherited protocol list with
the supported transports permitted by Git configuration.

| Inherited value | Behavior |
|---|---|
| Unset | Evaluate all supported transports. |
| Empty | Deny all transports. |
| Colon-separated list | Evaluate only explicitly listed supported transports. |

Protocol names in the inherited list are matched exactly.

A configuration policy cannot restore a protocol excluded by
the inherited environment.

### GIT_PROTOCOL_FROM_USER

This variable controls eligibility for transports whose
effective policy is `user`.

NomadRelay Dist applies the following rules:

| Value | User-origin access |
|---|---|
| Unset | Enabled |
| `1` | Enabled |
| Any other value, including an empty value | Disabled |

With the application defaults, disabling user-origin access
excludes local file transport.

## Effective permissions

The following examples assume default settings for any
configuration or environment value not explicitly specified.

| Configuration or environment | Allowed protocols |
|---|---|
| Default settings | `https:ssh:file` |
| `GIT_ALLOW_PROTOCOL=https` | `https` |
| `GIT_ALLOW_PROTOCOL=https:ssh` | `https:ssh` |
| `GIT_ALLOW_PROTOCOL=http` | None |
| `GIT_ALLOW_PROTOCOL` set to an empty value | None |
| `GIT_PROTOCOL_FROM_USER=0` | `https:ssh` |
| `protocol.file.allow=never` | `https:ssh` |
| `protocol.ssh.allow=never` | `https:file` |
| `protocol.allow=never` | None |

Permissions are combined restrictively.

For example, an inherited `GIT_ALLOW_PROTOCOL=https:ssh`
combined with `protocol.ssh.allow=never` permits only HTTPS.

The resulting protocol list follows a deterministic order
and contains no duplicate entries.

## Fetch environment

The Git fetch process inherits the existing environment with
two command-specific overrides.

| Variable | Value |
|---|---|
| `GIT_ALLOW_PROTOCOL` | Effective colon-separated protocol list |
| `LC_ALL` | `C` |

The locale override provides consistent Git diagnostics
across different system locales.

### URL rewriting

Git configuration can rewrite repository URLs through
`url.<base>.insteadOf`.

A remote URL may therefore use a different transport after
Git processes its configuration.

Passing the effective protocol list through
`GIT_ALLOW_PROTOCOL` allows Git to enforce restrictions
against the resulting transport.

This complements the initial remote argument validation.

## Security boundaries

The transport policy restricts protocol selection during
remote fetching.

It does not provide:

- Remote host allowlisting.
- Repository ownership verification.
- Credential isolation.
- Git configuration isolation.
- Filesystem sandboxing.
- Commit signature verification.

Callers must independently establish trust in repository
locations, Git configuration and authentication mechanisms.

## Related documentation

- [Remote distribution inspection](remote-inspection.md)
- [Distribution comparison](distribution-comparison.md)


## Publication destinations

[Publication](publish.md) and its simulation require a literal URL or
an explicit repository path. A fetch URL rewritten by Git is rejected
before inspection. Publication uses a temporary in-process Git remote
configuration with an explicit push URL to prevent pushInsteadOf from
redirecting the write. No permanent remote is added.
