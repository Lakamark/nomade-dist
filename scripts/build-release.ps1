#Requires -Version 5.1
[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [string]$Version,
    [string]$Distribution = 'Ubuntu'
)
$ErrorActionPreference = 'Stop'
$number = '(?:0|[1-9][0-9]*)'
$id = "(?:$number|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)"
if ($Version -cnotmatch "\Av$number\.$number\.$number(?:-$id(?:\.$id)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?\z") {
    throw 'Expected a version such as v0.1.0-alpha.1.'
}

$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root 'dist'
$final = Join-Path $dist $Version
if (Test-Path -LiteralPath $final) { throw "Already exists: $final" }
$docs = @('README.md','LICENSE','DISCLAIMER.md','CHANGELOG.md','nomade-dist.example.json')
# Include tracked guides only, preserving relative links in the README.
$guides = @(git -C $root ls-files -- docs/)
if ($LASTEXITCODE -ne 0 -or $guides -notcontains 'docs/installation.md') {
    throw 'Cannot collect tracked documentation from the release checkout.'
}
$docs += $guides
foreach ($file in $docs) {
    if (!(Test-Path -LiteralPath (Join-Path $root $file) -PathType Leaf)) {
        throw "Missing release file: $file"
    }
}
$linuxScript = @'
set -eu
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
archive=$PWD/$1
shift
install -m 755 nomade-dist "$work/nomade-dist"
for file in "$@"; do
    install -D -m 644 "$file" "$work/$file"
done
tar -czf "$archive" -C "$work" nomade-dist "$@"
mkdir "$work/check"
tar -xzf "$archive" -C "$work/check"
test -x "$work/check/nomade-dist"
for file in nomade-dist "$@"; do cmp "$file" "$work/check/$file"; done
'@
$oldOS = $env:GOOS
$oldArch = $env:GOARCH
$oldCGO = $env:CGO_ENABLED
$work = Join-Path $dist ('.build-' + [guid]::NewGuid())
$out = Join-Path $work 'archives'
$flags = "-X github.com/Lakamark/nomade-dist/internal/cli.version=$Version"
$hashes = @()
Push-Location -LiteralPath $root
try {
    New-Item -ItemType Directory -Path $out -Force | Out-Null
    $env:CGO_ENABLED = '0'
    foreach ($target in 'windows_amd64','linux_amd64','linux_arm64') {
        $env:GOOS, $env:GOARCH = $target.Split('_')
        $win = $env:GOOS -eq 'windows'
        $exe = if ($win) { 'nomade-dist.exe' } else { 'nomade-dist' }
        $suffix = if ($win) { 'zip' } else { 'tar.gz' }
        $name = "nomade-dist_$($Version.Substring(1))_$target.$suffix"
        $archive = Join-Path $out $name
        $stage = Join-Path $work $target
        New-Item -ItemType Directory -Path $stage | Out-Null
        $binary = Join-Path $stage $exe
        Write-Host "Building $name"
        go build -trimpath -ldflags $flags -o $binary ./cmd/nomade-dist
        if ($LASTEXITCODE -ne 0) { throw "Build failed: $target" }
        foreach ($file in $docs) {
            $destination = Join-Path $stage $file
            [IO.Directory]::CreateDirectory((Split-Path -Parent $destination)) | Out-Null
            Copy-Item -LiteralPath (Join-Path $root $file) -Destination $destination
        }
        if ($win) {
            # Pass the docs directory as one entry so nested files keep their paths.
            $paths = @(Get-ChildItem -LiteralPath $stage | Select-Object -ExpandProperty FullName)
            Compress-Archive -LiteralPath $paths -DestinationPath $archive
            $check = Join-Path $work 'verify'
            Expand-Archive -LiteralPath $archive -DestinationPath $check
            foreach ($file in (@($exe) + $docs)) {
                $original = Get-FileHash -LiteralPath (Join-Path $stage $file)
                $copy = Get-FileHash -LiteralPath (Join-Path $check $file)
                if ($original.Hash -ne $copy.Hash) { throw "ZIP mismatch: $file" }
            }
            $actual = & (Join-Path $check $exe) --version
            if ($LASTEXITCODE -ne 0 -or $actual -cne "NomadeDist $Version") {
                throw "Unexpected Windows version: $actual"
            }
        } else {
            $script = Join-Path $stage 'pack.sh'
            [IO.File]::WriteAllText($script, ($linuxScript -replace '\r','') + [char]10, [Text.Encoding]::ASCII)
            wsl.exe -d $Distribution --cd $stage --exec sh pack.sh $name @docs
            if ($LASTEXITCODE -ne 0) { throw "Linux packaging failed: $target" }
            Move-Item -LiteralPath (Join-Path $stage $name) -Destination $archive
        }
        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        $hashes += "$hash  $name"
    }
    [IO.File]::WriteAllText((Join-Path $out 'checksums.txt'), ($hashes -join [char]10) + [char]10, [Text.Encoding]::ASCII)
    [IO.Directory]::Move($out, $final)
    Write-Host "Release ready: $final" -ForegroundColor Green
}
finally {
    $env:GOOS = $oldOS
    $env:GOARCH = $oldArch
    $env:CGO_ENABLED = $oldCGO
    Pop-Location
    if (Test-Path -LiteralPath $work) {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
}
