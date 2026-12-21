# Build and run NomadeDist

Build with Go 1.27.5 or later. The CLI uses the Go standard library.
At runtime, keep Git with `git subtree` support on PATH. The compiled
binary can run without a Go installation on a compatible machine.

Clone the tool alongside your monorepo and check out the revision you
intend to build. These instructions target the renamed module. Check
that `go.mod` declares `github.com/Lakamark/nomade-dist`.

```sh
git clone https://github.com/Lakamark/nomade-dist.git
cd nomade-dist
go version
git --version
git subtree -h
```

If your default branch still uses the former module name, run
`git switch docs/standalone-documentation` in the fresh clone before building.

`git subtree -h` should print subtree usage. If Git reports an unknown
command, install the subtree helper for your Git distribution.

## Linux

```sh
go build -o nomade-dist ./cmd/nomade-dist
./nomade-dist --help
export PATH="$PWD:$PATH"
```

## Windows PowerShell

```powershell
go build -o nomade-dist.exe ./cmd/nomade-dist
.\nomade-dist.exe --help
$env:Path = "$($PWD.Path);$env:Path"
```

These PATH changes last for the current shell. For regular use, place
the executable in a trusted directory already on PATH. Switch to your
monorepo root before following [Getting started](getting-started.md).
