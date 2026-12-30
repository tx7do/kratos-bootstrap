#Requires -Version 5.1

<#
.SYNOPSIS
    Recursively upgrade all Go module dependencies in the monorepo.

.DESCRIPTION
    Traverses every directory containing a go.mod file and runs:
      go get -u ./...
      go mod tidy
#>

$ErrorActionPreference = "Stop"

# Resolve root directory from script location.
$RootDir = Split-Path -Parent $MyInvocation.MyCommand.Path

function Write-Status {
    param(
        [string]$Message,
        [ConsoleColor]$Color = [ConsoleColor]::White
    )
    Write-Host $Message -ForegroundColor $Color
}

function Upgrade-Module {
    param([string]$ModDir)

    # Relative path for display.
    $relPath = $ModDir.Substring($RootDir.Length).TrimStart('\', '/')
    if (-not $relPath) { $relPath = "(root)" }

    Write-Status "[upgrade] $relPath" ([ConsoleColor]::Cyan)

    # go get -u ./...
    Push-Location $ModDir
    $prevPref = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $output = & go get -u ./... 2>&1 | Out-String
        $getCode = $LASTEXITCODE
        if ($getCode -ne 0) {
            $ErrorActionPreference = $prevPref
            Write-Status "  X go get -u failed:" ([ConsoleColor]::Red)
            Write-Host $output
            return @{ Success = $false; FailedAt = "go get" }
        }

        # go mod tidy
        $output = & go mod tidy 2>&1 | Out-String
        $tidyCode = $LASTEXITCODE
        if ($tidyCode -ne 0) {
            $ErrorActionPreference = $prevPref
            Write-Status "  X go mod tidy failed:" ([ConsoleColor]::Red)
            Write-Host $output
            return @{ Success = $false; FailedAt = "go mod tidy" }
        }
    }
    finally {
        $ErrorActionPreference = $prevPref
        Pop-Location
    }

    Write-Status "  V done" ([ConsoleColor]::Green)
    return @{ Success = $true }
}

# Modules pinned due to upstream incompatible/split dependencies.
$SkipModules = @(
    "database\weaviate" # weaviate v1.40+ split grpc/generated/protocol and v1.39+ broke weaviate-go-client/v4
    "database\milvus"   # milvus-proto/go-api/v2 v2.6+ broke milvus-sdk-go/v2 v2.4.2
)

# Find all go.mod files, excluding .git and .idea directories.
$modFiles = Get-ChildItem -Path $RootDir -Filter "go.mod" -Recurse -File |
    Where-Object {
        $_.FullName -notmatch '[\\/]\.git[\\/]' -and
        $_.FullName -notmatch '[\\/]\.idea[\\/]'
    }

$Total = $modFiles.Count
$Success = 0
$Skipped = 0
$Failed = @()

foreach ($modFile in $modFiles) {
    $modDir = Split-Path -Parent $modFile.FullName
    $relPath = $modDir.Substring($RootDir.Length).TrimStart('\', '/')
    if (-not $relPath) { $relPath = "(root)" }

    if ($SkipModules -contains $relPath) {
        Write-Status "[skip] $relPath (pinned upstream dependency)" ([ConsoleColor]::Yellow)
        $Skipped++
        continue
    }

    $result = Upgrade-Module -ModDir $modDir
    if ($result.Success) {
        $Success++
    } else {
        $Failed += "$relPath ($($result.FailedAt))"
    }
}

# Summary.
Write-Host ""
Write-Status "=== Summary ===" ([ConsoleColor]::Cyan)
Write-Host "Total modules: $Total"
Write-Status "Succeeded:     $Success" ([ConsoleColor]::Green)
if ($Skipped -gt 0) {
    Write-Status "Skipped:       $Skipped" ([ConsoleColor]::Yellow)
}

if ($Failed.Count -gt 0) {
    Write-Status "Failed:        $($Failed.Count)" ([ConsoleColor]::Red)
    Write-Host ""
    Write-Status "Failed modules:" ([ConsoleColor]::Red)
    foreach ($f in $Failed) {
        Write-Host "  X $f"
    }
    exit 1
} else {
    Write-Status "All modules upgraded successfully!" ([ConsoleColor]::Green)
}