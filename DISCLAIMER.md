# Repository safety and disclaimer

NomadeDist is experimental software. A wrong destination or package
selection can expose private code, disclose secrets from earlier commits
or trigger deployments. Changes to Git references can also cause data loss.

## Verify your authority before each operation

As the developer or operator, you are responsible for checking ownership
and permissions for every source and destination repository. Only manage
repositories you own or have explicit permission from the owner or an
authorized administrator to manage. Confirm that the permission covers
the specific action, branch and content involved. If you are unsure, stop
and ask the owner.

Read access to a source repository does not establish permission to
redistribute its contents. Check the rights to publish third-party code
and the organization's rules for private data. Apply the same checks to
automation and CI accounts. Use credentials with only the permissions
required for the task.

## Before publishing

1. Keep an independent backup of important repositories and test the
   workflow in a disposable repository first.
2. Verify the source commit, package prefix, destination owner, repository
   URL, branch and visibility. Check which workflows a push may trigger.
3. Review the extracted history as well as the current files. A secret
   deleted from the latest version may still appear in earlier commits.
4. Run `nomade-dist publish <package> --dry-run` after preparation.
   Simulation cannot verify ownership, authorization or server-side rules.
5. Review the proposed update before confirming. The `--yes` flag skips
   the interactive prompt and can authorize a real push. Use it only in
   automation with independent approval controls.

Local operations also have side effects. Inspection can create cache
references, preparation stores a local snapshot, and `discard` immediately
removes a preparation and its metadata. If publication is interrupted,
[verify the remote branch and local state](docs/publish.md) before retrying.

## License and warranty

The [MIT License](LICENSE) applies to NomadeDist. It grants no rights
over repositories or content managed with the tool. The software is
provided as is, without warranty, subject to applicable law. This safety
notice adds no conditions to the MIT License and does not limit rights
or remedies that applicable law makes mandatory.
