# Distribute through a pull request

Use `review` when the distribution repository requires a pull request
or requires the proposed branch to include the latest base commit.
You need permission to create a branch in that repository. Check the
configured URL and the history you intend to share before proceeding.

## Preview and push

Run these commands from the monorepo root, replacing `core` with your
configured package name.

```sh
nomade-dist status core --verbose
nomade-dist review core --dry-run --json
nomade-dist review core
```

The preview fetches the base and checks branch availability. It may
populate the extraction cache. It creates no merge commit and pushes
nothing. Each invocation inspects the current committed source again.
Review the base and source IDs before typing `yes`. Automation can use
`--yes` instead of an interactive prompt. Combining it with `--dry-run`
is an error.

The command creates a branch named
`distribution/<package>-<source12>-<base12>` in the configured repository.
It leaves the configured base branch, checkout and any local preparation
untouched. No separate `prepare` or `discard` step is required.

Open a pull request in the distribution repository from the printed
branch into the configured base. For example, on GitHub you can use
the following PowerShell commands with GitHub CLI after reviewing the
preview. This example performs the push, so run it instead of the
interactive push above.

```powershell
$output = nomade-dist review core --yes --json
if ($LASTEXITCODE -ne 0) { throw "Review push failed" }
$review = ($output -join "`n") | ConvertFrom-Json -ErrorAction Stop
gh pr create --repo Lakamark/nomad-relay-core --base $review.base_branch --head $review.review_branch --web
```

Wait for required checks and use a **merge commit**. Squashing or
rebasing can remove the shared extracted commit from the base history.
After merging, run `nomade-dist status core`. Identical trees can be up
to date even when the remote has extra merge commits.

## History rules

- A fast-forward uses the extracted commit directly.
- For divergent histories, the current remote tree must equal the tree
  of the single best common ancestor. The new commit has the remote
  tip as first parent, the extracted tip as second parent and exactly
  the extracted tree. Git needs a configured author and committer.
- Equal content, missing or ambiguous ancestry, a source behind the
  destination, and independent remote content changes block review.
  Reconcile independent changes in the monorepo before trying again.

The comparison considers net tree changes, including modes and deletions.
It does not infer anything from commit messages or query hosting rules.
`status` still describes the graph. `prepare` and `publish` retain their
existing fast-forward requirements.

## Verification and recovery

The push uses a creation-only lease. The CLI checks the base again
before pushing and verifies both tips afterwards. Another writer can
still advance the base during or after the push. If a check fails or
the push times out, inspect both branches before retrying. A review
branch may already exist. The CLI never retries or deletes it.
If the base advances, inspect the new changes and preview a fresh
review. An existing branch with the same name blocks a new review.

JSON includes `package`, `base_branch`, `remote_commit`, `local_commit`,
`review_branch`, `needs_merge` and `dry_run`. A verified push also
returns `review_commit`. Exit codes are 0 for success, 1 for failure,
2 for invalid arguments or unavailable prompting, and 130 for interruption.
