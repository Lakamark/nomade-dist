# Security policy

NomadeDist is an experimental Git distribution tool. It can publish
committed history, including files that were removed in later commits.
Review the [repository safety notice](DISCLAIMER.md) before publishing.

## Report a vulnerability

Please keep vulnerability details out of public issues, pull requests,
discussions and CI logs.

Open [NomadeDist security advisories](https://github.com/Lakamark/nomade-dist/security/advisories)
and select **Report a vulnerability** if available. If the button is
missing, ask the maintainer for a private reporting channel in a new
issue. Include only the request for a private channel. Wait for a
private channel before sharing any technical details.

In your private report, include what you can safely share.

- The affected NomadeDist version, Git version and operating system.
- The command involved and the expected and observed behavior.
- The potential impact, such as publishing to an unintended branch,
  exposing credentials or changing unrelated Git references.
- Steps to reproduce with disposable local repositories and synthetic data.

Remove credentials, personal paths, private repository URLs and sensitive
commit contents from examples. Do not attach unredacted logs or a copy
of a private repository. If a credential was exposed, revoke or rotate
it through its provider before sending the report.

## Versions and response

During the alpha phase, please identify the affected release and note
whether the behavior also occurs on the latest prerelease, if safe to
check. Reports about older builds are welcome.

The maintainer reviews reports as availability permits. There is no
guaranteed response time, fix date or backport schedule. Please coordinate
public disclosure with the maintainer through the private report.
