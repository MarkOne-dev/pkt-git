#Requires -Version 5.1
<#
.SYNOPSIS
Minimalist installer for the pkt-git Go binary on Windows.

.DESCRIPTION
Resolves a prebuilt pkt.exe (local, built from source with Go, or downloaded
from GitHub Releases), installs it atomically into a per-user directory,
updates the user PATH, and syncs bundled agent skills.
#>
[CmdletBinding()]
param(
    [string]$BinDir,
    [switch]$WithFonts,
    [switch]$NonInteractive
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repo = if ($env:PKTG_REPO) { $env:PKTG_REPO } else { "MarkOne-dev/pkt-git" }
$scriptDir = if ($MyInvocation.MyCommand.Path) { Split-Path -Parent $MyInvocation.MyCommand.Path } else { "" }
$rootDir = if ($scriptDir) { Split-Path -Parent $scriptDir } else { "" }
$workDir = Join-Path ([System.IO.Path]::GetTempPath()) ("pkt-git-install-" + [guid]::NewGuid().ToString("N"))
$tmpTarget = $null

$useColor = (-not $env:NO_COLOR) -and (-not [Console]::IsOutputRedirected)

function Write-StepInfo([string]$Message) {
    if ($useColor) { Write-Host "  ℹ " -ForegroundColor Cyan -NoNewline; Write-Host $Message }
    else { Write-Host "  [info] $Message" }
}

function Write-StepOk([string]$Message) {
    if ($useColor) { Write-Host "  ✔ " -ForegroundColor Green -NoNewline; Write-Host $Message }
    else { Write-Host "  [ok] $Message" }
}

function Write-StepWarn([string]$Message) {
    if ($useColor) { Write-Host "  ⚠ " -ForegroundColor Yellow -NoNewline; Write-Host $Message }
    else { Write-Host "  [warn] $Message" }
}

function Test-PathEntry([string]$PathValue, [string]$Entry) {
    if ([string]::IsNullOrWhiteSpace($PathValue)) { return $false }
    $normalized = $Entry.TrimEnd([char[]]@('\', '/'))
    foreach ($part in ($PathValue -split ';')) {
        if ([string]::IsNullOrWhiteSpace($part)) { continue }
        if ($part.TrimEnd([char[]]@('\', '/')) -ieq $normalized) { return $true }
    }
    return $false
}

function Install-GitIfMissing {
    if (Get-Command git -ErrorAction SilentlyContinue) { return }
    Write-StepInfo "Git not found; attempting automatic installation via winget..."
    if (Get-Command winget -ErrorAction SilentlyContinue) {
        try {
            & winget install --id Git.Git -e --source winget --accept-source-agreements --accept-package-agreements --silent | Out-Null
            if ($LASTEXITCODE -eq 0) {
                Write-StepOk "Installed Git via winget"
                return
            }
        }
        catch {}
    }
    Write-StepWarn "Could not auto-install Git. Install it from https://git-scm.com/"
}

function Configure-GitIdentityIfMissing {
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) { return }
    $userName = & git config user.name 2>$null
    $userEmail = & git config user.email 2>$null
    if (-not [string]::IsNullOrWhiteSpace($userName) -and -not [string]::IsNullOrWhiteSpace($userEmail)) { return }

    $skipPrompt = $NonInteractive -or ($env:CI -eq "1") -or ($env:PKTG_NONINTERACTIVE -eq "1") -or (-not [Environment]::UserInteractive)
    if ($skipPrompt) { return }

    Write-Host ""
    Write-StepInfo "Git identity is not configured yet (needed for commits)."
    if ([string]::IsNullOrWhiteSpace($userName)) {
        $userName = Read-Host "    Name "
        if (-not [string]::IsNullOrWhiteSpace($userName)) { & git config --global user.name $userName }
    }
    if ([string]::IsNullOrWhiteSpace($userEmail)) {
        $userEmail = Read-Host "    Email"
        if (-not [string]::IsNullOrWhiteSpace($userEmail)) { & git config --global user.email $userEmail }
    }
}

function Install-NerdFontIfRequested {
    $wantFonts = $WithFonts -or ($env:PKTG_WITH_FONTS -eq "1")
    if (-not $wantFonts -or ($env:PKTG_SKIP_FONTS -eq "1")) { return }

    $userFontsDir = Join-Path $env:LOCALAPPDATA "Microsoft\Windows\Fonts"
    if ((Test-Path $userFontsDir) -and (Get-ChildItem -Path $userFontsDir -Filter "*Nerd*" -ErrorAction SilentlyContinue)) {
        Write-StepOk "Nerd Font already installed"
        return
    }

    if (Get-Command winget -ErrorAction SilentlyContinue) {
        try {
            & winget install --id "DEVCOM.JetBrainsMonoNerdFont" -e --source winget --accept-source-agreements --accept-package-agreements --silent | Out-Null
            if ($LASTEXITCODE -eq 0) {
                Write-StepOk "Installed JetBrainsMono Nerd Font"
                return
            }
        }
        catch {}
    }
    Write-StepWarn "Could not auto-install Nerd Font (optional: https://www.nerdfonts.com)"
}

function Resolve-Binary([string]$TempDir) {
    if ($env:PKTG_SOURCE) {
        if (-not (Test-Path -LiteralPath $env:PKTG_SOURCE -PathType Leaf)) {
            throw "PKTG_SOURCE binary not found: $($env:PKTG_SOURCE)"
        }
        return $env:PKTG_SOURCE
    }

    if ($rootDir) {
        foreach ($candidate in @(
            (Join-Path $rootDir "bin\pkt.exe"),
            (Join-Path $rootDir "dist\pkt_windows_amd64.exe"),
            (Join-Path $rootDir "pkt.exe")
        )) {
            if (Test-Path -LiteralPath $candidate -PathType Leaf) {
                Write-StepOk "Using prebuilt binary ($candidate)"
                return $candidate
            }
        }

        if ((Test-Path -LiteralPath (Join-Path $rootDir "go.mod")) -and (Get-Command go -ErrorAction SilentlyContinue)) {
            $buildTarget = Join-Path $TempDir "pkt.exe"
            $previousCgo = $env:CGO_ENABLED
            Push-Location $rootDir
            try {
                $env:CGO_ENABLED = "0"
                $version = "0.1.0"
                try {
                    $gitVer = (& git describe --tags --always 2>$null)
                    if ($LASTEXITCODE -eq 0 -and $gitVer) { $version = $gitVer.Trim() }
                }
                catch {}
                $ldflags = "-s -w -X github.com/MarkOne-dev/pkt-git/internal/config.Version=$version"
                & go build -ldflags $ldflags -o $buildTarget ./cmd/pkt
                if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE." }
                Write-StepOk "Built pkt ($version) from source"
                return $buildTarget
            }
            finally {
                if ($null -eq $previousCgo) { Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue }
                else { $env:CGO_ENABLED = $previousCgo }
                Pop-Location
            }
        }
    }

    $downloaded = Join-Path $TempDir "pkt.exe"
    $url = "https://github.com/$repo/releases/latest/download/pkt_windows_amd64.exe"
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $url -OutFile $downloaded -UseBasicParsing -TimeoutSec 60
    Write-StepOk "Downloaded pkt_windows_amd64.exe from GitHub Releases"
    return $downloaded
}

try {
    New-Item -ItemType Directory -Path $workDir -Force | Out-Null

    Write-Host ""
    if ($useColor) {
        Write-Host "  pkt-git " -ForegroundColor White -NoNewline
        Write-Host "installer (windows/amd64)" -ForegroundColor DarkGray
    }
    else {
        Write-Host "  pkt-git installer (windows/amd64)"
    }
    Write-Host ""

    Install-GitIfMissing
    Install-NerdFontIfRequested

    if (-not $BinDir) {
        $BinDir = if ($env:PKTG_BIN_DIR) { $env:PKTG_BIN_DIR } else { Join-Path $HOME ".local\bin" }
    }
    $target = Join-Path $BinDir "pkt.exe"
    $source = Resolve-Binary $workDir

    New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
    $tmpTarget = Join-Path $BinDir (".pkt-" + [guid]::NewGuid().ToString("N") + ".tmp")
    Copy-Item -LiteralPath $source -Destination $tmpTarget
    if (Test-Path -LiteralPath $target) { Remove-Item -LiteralPath $target -Force }
    Move-Item -LiteralPath $tmpTarget -Destination $target
    $tmpTarget = $null
    Write-StepOk "Installed binary to $target"

    if ($env:PKTG_SKIP_PATH -ne "1") {
        $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
        if (-not (Test-PathEntry $userPath $BinDir)) {
            $newPath = if ([string]::IsNullOrWhiteSpace($userPath)) { $BinDir } else { $userPath.TrimEnd(';') + ';' + $BinDir }
            [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
            Write-StepOk "Added $BinDir to user PATH"
        }
        if (-not (Test-PathEntry $env:PATH $BinDir)) {
            $env:PATH = $env:PATH.TrimEnd(';') + ';' + $BinDir
        }
    }

    $skipInteractive = $NonInteractive -or ($env:CI -eq "1") -or ($env:PKTG_NONINTERACTIVE -eq "1") -or (-not [Environment]::UserInteractive) -or [Console]::IsOutputRedirected
    if (-not $skipInteractive) {
        & $target setup
    }
    elseif ($env:PKTG_SKIP_SKILLS -ne "1") {
        & $target skills | Out-Null
        if ($LASTEXITCODE -eq 0) { Write-StepOk "Synced agent skills" }
    }

    $ver = (& $target --version 2>$null)
    if (-not $ver) { $ver = "installed" }

    Write-Host ""
    if ($useColor) {
        Write-Host "  Done! " -ForegroundColor Green -NoNewline
        Write-Host "$ver is ready."
        Write-Host "  Next: " -ForegroundColor DarkGray -NoNewline
        Write-Host "run " -NoNewline
        Write-Host "pkt init" -ForegroundColor Cyan -NoNewline
        Write-Host " in your lab folder, or " -NoNewline
        Write-Host "pkt doctor" -ForegroundColor Cyan -NoNewline
        Write-Host " to check your setup."
    }
    else {
        Write-Host "  Done! $ver is ready."
        Write-Host "  Next: run 'pkt init' in your lab folder, or 'pkt doctor' to check your setup."
    }
    Write-Host ""
}
finally {
    if ($tmpTarget -and (Test-Path -LiteralPath $tmpTarget)) { Remove-Item -LiteralPath $tmpTarget -Force }
    if (Test-Path -LiteralPath $workDir) { Remove-Item -LiteralPath $workDir -Recurse -Force }
}
