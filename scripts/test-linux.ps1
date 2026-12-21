#Requires -Version 5.1
[CmdletBinding()]
param(
    [string]$Run = '.',
    [ValidateRange(1, 1000000)]
    [int]$Count = 1,
    [switch]$Shuffle,
    [string]$Timeout = '180s',
    [string]$Distribution = 'Ubuntu',
    [string]$Package = './...'
)

$ErrorActionPreference = 'Stop'
$timer = [System.Diagnostics.Stopwatch]::StartNew()
$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path ([IO.Path]::GetTempPath()) ('nomade-dist-' + [guid]::NewGuid())
$linuxDir = $null
$result = 0

function Build-LinuxTests {
    $oldOS = $env:GOOS
    $oldArch = $env:GOARCH
    $oldCGO = $env:CGO_ENABLED
    try {
        $env:GOOS = 'linux'
        $env:GOARCH = 'amd64'
        $env:CGO_ENABLED = '0'

        $format = '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}|{{.Dir}}{{end}}'
        $packages = @(go list -f $format -- $Package)
        if ($LASTEXITCODE -ne 0 -or !$packages.Count) {
            throw "Cannot find Linux test packages for $Package"
        }

        $index = 0
        foreach ($entry in $packages) {
            $name, $directory = $entry -split '[|]', 2
            if (!$directory) { throw "Missing package directory for $name" }
            $index++
            $file = "suite-$index.test"
            Write-Host "Build  $name"
            go test -c -o (Join-Path $work $file) $name | Out-Host
            if ($LASTEXITCODE -ne 0) { throw "Build failed for $name" }
            [PSCustomObject]@{ Package = $name; File = $file; Directory = $directory }
        }
    }
    finally {
        $env:GOOS = $oldOS
        $env:GOARCH = $oldArch
        $env:CGO_ENABLED = $oldCGO
    }
}

$flags = @("-test.run=$Run", "-test.count=$Count", "-test.timeout=$Timeout")
if ($Shuffle) { $flags += '-test.shuffle=on' }
if ($PSBoundParameters['Verbose']) { $flags += '-test.v' }

Push-Location -LiteralPath $root
try {
    New-Item -ItemType Directory -Path $work | Out-Null
    $suites = @(Build-LinuxTests)

    $temp = wsl.exe -d $Distribution --exec mktemp -d /tmp/nomade-dist.XXXXXXXXXX
    if ($LASTEXITCODE -ne 0 -or $temp -notmatch '^/tmp/nomade-dist\.[a-zA-Z0-9]{10}$') {
        throw 'Cannot create a private WSL test directory.'
    }
    $linuxDir = $temp
    foreach ($suite in $suites) {
        # Match go test's working directory while keeping the binary in Linux.
        $dir = $suite.Directory
        $binary = "$linuxDir/$($suite.File)"
        wsl.exe -d $Distribution --cd $work --exec install -D -m 700 $suite.File $binary
        if ($LASTEXITCODE -ne 0) { throw "Cannot install $($suite.File)" }

        Write-Host "Test   $($suite.Package)" -ForegroundColor Cyan
        wsl.exe -d $Distribution --cd $dir --exec $binary @flags
        $code = $LASTEXITCODE
        if ($code -ne 0) {
            if ($result -eq 0) { $result = $code }
            Write-Warning "$($suite.Package) failed (exit $code)"
        }
    }
}
catch {
    Write-Warning $_.Exception.Message
    $result = 1
}
finally {
    Pop-Location
    if ($linuxDir) {
        wsl.exe -d $Distribution --exec rm -rf -- $linuxDir
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "Cannot remove $linuxDir"
            if ($result -eq 0) { $result = 1 }
        }
    }
    if (Test-Path -LiteralPath $work) {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
    $timer.Stop()
    Write-Host ("Total: {0:N2} s" -f $timer.Elapsed.TotalSeconds)
}
exit $result
