# Install NomadeDist

NomadeDist is a standalone command-line tool for inspecting and
distributing packages from Git monorepos.

You can install a precompiled executable when available or build
NomadeDist from source.

## Requirements

- Git installed and available on PATH.
- Git subtree support.
- Git support for `git show-ref --exists`.
- A complete Git history for distribution inspection.
- A compatible operating system and processor architecture.

Precompiled executables do not require a Go installation.

Verify your Git installation before continuing.

```sh
git --version
git subtree -h
```

The subtree command should display its usage information.

> [!WARNING]
> NomadeDist can modify local Git references and publish committed
> history to remote repositories. Review the
> [repository safety notice](../DISCLAIMER.md) before use.

## Install a precompiled executable

Download the archive matching your operating system and processor
architecture from [GitHub Releases](https://github.com/Lakamark/nomade-dist/releases).

The following examples target `v0.1.0-alpha.3`. If the release
archives are not available yet, build from source instead.

| Operating system | Architecture | Archive |
|---|---|---|
| Windows | AMD64 | `nomade-dist_0.1.0-alpha.3_windows_amd64.zip` |
| Linux | AMD64 | `nomade-dist_0.1.0-alpha.3_linux_amd64.tar.gz` |
| Linux | ARM64 | `nomade-dist_0.1.0-alpha.3_linux_arm64.tar.gz` |

Download `checksums.txt` alongside the selected archive.

### Windows PowerShell

Open PowerShell in the download directory.

Verify the archive checksum.

```powershell
$archive = "nomade-dist_0.1.0-alpha.3_windows_amd64.zip"

Get-FileHash -Algorithm SHA256 -Path $archive

Get-Content .\checksums.txt
```

Compare the calculated hash with the corresponding entry in
`checksums.txt`. Stop if the hashes differ.

Extract the archive and verify the executable.

```powershell
Expand-Archive -Path $archive -DestinationPath .\nomade-dist

.\nomade-dist\nomade-dist.exe --version
.\nomade-dist\nomade-dist.exe --help
```

Add the installation directory to the current PowerShell session.

```powershell
$installDir = (Resolve-Path .\nomade-dist).Path
$env:Path = "$installDir;$env:Path"
```

### Linux

Check your processor architecture.

```sh
uname -m
```

Use the AMD64 archive for `x86_64` or the ARM64 archive for `aarch64`.

The following example uses AMD64.

```sh
archive="nomade-dist_0.1.0-alpha.3_linux_amd64.tar.gz"

sha256sum "$archive"
cat checksums.txt
```

Compare the calculated hash with the corresponding entry in
`checksums.txt`. Stop if the hashes differ.

Extract the archive and install the executable for your user.

```sh
mkdir nomade-dist
tar -xzf "$archive" -C nomade-dist

mkdir -p "$HOME/.local/bin"
install -m 755 nomade-dist/nomade-dist "$HOME/.local/bin/nomade-dist"

export PATH="$HOME/.local/bin:$PATH"

nomade-dist --version
nomade-dist --help
```

### Verify the installation

```sh
nomade-dist --version
```

Expected output for the version used in these examples.

```text
NomadeDist v0.1.0-alpha.3
```

The PATH changes above apply to the current shell session.
For persistent access, add the installation directory to your
user PATH or shell configuration.

## Build from source

Building NomadeDist requires Go 1.27.5 or later.

The project uses the Go standard library and `golang.org/x/sys`
for Windows-specific process management. Go resolves module
dependencies during compilation.

Clone the repository alongside your monorepo.

```sh
git clone https://github.com/Lakamark/nomade-dist.git
cd nomade-dist

go version
go mod download
go mod verify
```

### Linux

```sh
go build -o nomade-dist ./cmd/nomade-dist

./nomade-dist --version
./nomade-dist --help

export PATH="$PWD:$PATH"
```

### Windows PowerShell

```powershell
go build -o nomade-dist.exe ./cmd/nomade-dist

.\nomade-dist.exe --version
.\nomade-dist.exe --help

$env:Path = "$($PWD.Path);$env:Path"
```

### Development builds

Local builds use the following version identifier by default.

```text
NomadeDist dev
```

Release builds receive their version identifier at compilation time.

## Next steps

Switch to the root of your source monorepo.

1. [Configure your packages](configuration.md).
2. [Inspect your first package](getting-started.md).
3. [Explore the available commands](commands/README.md).
4. [Review publication safeguards](publish.md).

Run the local environment diagnostic before inspecting packages.

```sh
nomade-dist doctor
nomade-dist list
```

## License

NomadeDist is distributed under the [MIT License](../LICENSE).

Review the [repository safety notice](../DISCLAIMER.md) before
performing operations on repositories you manage.