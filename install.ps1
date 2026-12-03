#!/usr/bin/env pwsh
$ErrorActionPreference = "Stop"

$Repo = if ($env:WX_MINI_VIDEO_REPO) { $env:WX_MINI_VIDEO_REPO } else { "muzijin701/wx-mini-video" }
$InstallDir = if ($env:WX_MINI_VIDEO_INSTALL_DIR) { $env:WX_MINI_VIDEO_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\wx-mini-video" }
$LocalArchive = $env:WX_MINI_VIDEO_ARCHIVE
$NoModifyPath = $env:WX_MINI_VIDEO_NO_MODIFY_PATH -eq "1"

$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("wx-mini-video-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $TempDir | Out-Null
$ExtractDir = Join-Path $TempDir "extract"

try {
    if ($LocalArchive) {
        $ArchivePath = (Resolve-Path $LocalArchive).Path
    } else {
        $ReleaseApi = "https://api.github.com/repos/$Repo/releases/latest"
        Write-Host "Fetching latest release metadata from $Repo..."
        $Release = Invoke-RestMethod -Uri $ReleaseApi -Headers @{ "User-Agent" = "wx-mini-video-installer" }
        $Asset = $Release.assets | Where-Object { $_.name -cmatch '^wx-mini-video-[0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.]+)?-windows-x86_64\.zip$' } | Select-Object -First 1
        if (-not $Asset) {
            $Asset = $Release.assets | Where-Object { $_.name -eq 'wx-mini-video-windows-amd64.zip' } | Select-Object -First 1
        }
        if (-not $Asset) {
            throw "No Windows ZIP found in latest release of $Repo."
        }
        $SumsAsset = $Release.assets | Where-Object { $_.name -eq "SHA256SUMS.txt" } | Select-Object -First 1
        if (-not $SumsAsset) {
            throw "No SHA256SUMS.txt asset found in latest release of $Repo."
        }

        $ArchivePath = Join-Path $TempDir $Asset.name
        Write-Host "Downloading $($Asset.name)..."
        Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $ArchivePath

        $SumsPath = Join-Path $TempDir "SHA256SUMS.txt"
        Invoke-WebRequest -Uri $SumsAsset.browser_download_url -OutFile $SumsPath
        $ExpectedHash = $null
        foreach ($line in (Get-Content -Path $SumsPath -Encoding UTF8)) {
            if ($line -match '^\s*([0-9a-fA-F]{64})\s+\*?(.+?)\s*$') {
                if ($Matches[2] -eq $Asset.name) {
                    $ExpectedHash = $Matches[1].ToLowerInvariant()
                    break
                }
            }
        }
        if (-not $ExpectedHash) {
            throw "Checksum entry for '$($Asset.name)' not found in SHA256SUMS.txt."
        }
        $ActualHash = (Get-FileHash -Algorithm SHA256 -Path $ArchivePath).Hash.ToLowerInvariant()
        if ($ActualHash -ne $ExpectedHash) {
            throw "SHA256 verification failed for $($Asset.name): expected $ExpectedHash, got $ActualHash."
        }
        Write-Host "Verified SHA256 checksum."
    }

    Write-Host "Extracting archive..."
    New-Item -ItemType Directory -Force -Path $ExtractDir | Out-Null
    Expand-Archive -Path $ArchivePath -DestinationPath $ExtractDir -Force

    $topEntries = @(Get-ChildItem -Path $ExtractDir)
    $sourceRoot = if ($topEntries.Count -eq 1 -and $topEntries[0].PSIsContainer -and -not (Test-Path (Join-Path $ExtractDir "wx-mini-video.exe"))) {
        $topEntries[0].FullName
    } else {
        $ExtractDir
    }
    if (-not (Test-Path (Join-Path $sourceRoot "wx-mini-video.exe"))) {
        throw "Archive verification failed: wx-mini-video.exe not found in extracted package."
    }

    # Installed binaries store config, certificates, logs, and default downloads in ~/.wx-mini-video.
    $BundledDataDir = Join-Path $sourceRoot "data"
    if (Test-Path $BundledDataDir) {
        Remove-Item -Path $BundledDataDir -Recurse -Force
    }

    $ParentDir = Split-Path -Parent $InstallDir
    if ($ParentDir) {
        New-Item -ItemType Directory -Force -Path $ParentDir | Out-Null
    }

    $BackupDir = $null
    $AllowedEntries = @("wx-mini-video.exe", "wxmv.cmd", "ffmpeg", "readme.md", "third-party-notices.md", ".wx-mini-video-install")
    if (Test-Path $InstallDir) {
        if (-not (Test-Path $InstallDir -PathType Container)) {
            throw "Install path '$InstallDir' exists and is not a directory."
        }
        foreach ($item in (Get-ChildItem -Force -Path $InstallDir)) {
            if ($AllowedEntries -notcontains $item.Name.ToLowerInvariant()) {
                throw "Refusing to overwrite non-empty directory '$InstallDir' containing unrelated entry '$($item.Name)'. Use a dedicated subdirectory such as '$env:LOCALAPPDATA\Programs\wx-mini-video'."
            }
        }
        $BackupDir = "$InstallDir.bak-$([Guid]::NewGuid().ToString('N').Substring(0, 8))"
        try {
            Move-Item -Path $InstallDir -Destination $BackupDir -ErrorAction Stop
        } catch {
            throw "Failed to move existing installation '$InstallDir' (is wx-mini-video still running? Stop it and retry): $($_.Exception.Message)"
        }
    }

    Write-Host "Installing to $InstallDir..."
    try {
        New-Item -ItemType Directory -Force -Path $InstallDir -ErrorAction Stop | Out-Null
        Get-ChildItem -Force -Path $sourceRoot | Copy-Item -Destination $InstallDir -Recurse -Force -ErrorAction Stop
        $MarkerPath = Join-Path $InstallDir ".wx-mini-video-install"
        Set-Content -Path $MarkerPath -Value "wx-mini-video" -Encoding UTF8
        $AliasPath = Join-Path $InstallDir "wxmv.cmd"
        Set-Content -Path $AliasPath -Value "@echo off`r`n`"%~dp0wx-mini-video.exe`" %*" -Encoding Ascii
        if ($BackupDir -and (Test-Path $BackupDir)) {
            Remove-Item -Path $BackupDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    } catch {
        Remove-Item -Path $InstallDir -Recurse -Force -ErrorAction SilentlyContinue
        if ($BackupDir -and (Test-Path $BackupDir)) {
            Move-Item -Path $BackupDir -Destination $InstallDir -ErrorAction SilentlyContinue
        }
        throw
    }

    if (-not $NoModifyPath) {
        $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
        $Entries = @()
        if ($UserPath) {
            $Entries = $UserPath -split ";" | Where-Object { $_ -ne "" }
        }
        $AlreadyInPath = $Entries | Where-Object { $_.TrimEnd("\") -ieq $InstallDir.TrimEnd("\") }
        if (-not $AlreadyInPath) {
            $NewPath = ($Entries + $InstallDir) -join ";"
            [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
            Write-Host "Added $InstallDir to User PATH. Restart your terminal to pick up PATH changes."
        }
    }

    $ExePath = Join-Path $InstallDir "wx-mini-video.exe"
    if (-not (Test-Path $ExePath)) {
        throw "Installation verification failed: $ExePath not found."
    }

    Write-Host "Installed wx-mini-video successfully!"
    Write-Host "Program directory: $InstallDir"
    Write-Host "Data directory:    $HOME\.wx-mini-video"
    Write-Host "Run: wx-mini-video (or short alias: wxmv)"
} finally {
    if (Test-Path $TempDir) {
        Remove-Item -Path $TempDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
