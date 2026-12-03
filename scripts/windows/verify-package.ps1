# 校验 Windows 发布包条目集合，并检查随包 ffmpeg、许可与第三方声明。
[CmdletBinding(DefaultParameterSetName = 'Verify')]
param(
    [Parameter(Mandatory = $true, ParameterSetName = 'Verify')]
    [string]$ZipPath,
    [Parameter(Mandatory = $true, ParameterSetName = 'Name')]
    [switch]$PrintArchiveName
)

$ErrorActionPreference = 'Stop'
$mainGo = Get-Content -LiteralPath (Join-Path $PSScriptRoot '../../main.go') -Raw
$version = [regex]::Match($mainGo, '(?m)^var[ \t]+AppVer[ \t]*=[ \t]*"v(\d+\.\d+\.\d+(?:[-.][0-9A-Za-z.]+)?)"')
if (-not $version.Success) {
    throw 'Cannot read AppVer from main.go.'
}
$archiveName = 'wx-mini-video-{0}-windows-x86_64.zip' -f $version.Groups[1].Value
if ($PrintArchiveName) {
    Write-Output $archiveName
    return
}
if ([System.IO.Path]::GetFileName($ZipPath) -cne $archiveName) {
    throw "Expected package filename: $archiveName"
}

$expected = @(
    'README.md',
    'wx-mini-video.exe',
    'data/',
    'ffmpeg/ffmpeg.exe',
    'ffmpeg/LICENSE.txt',
    'THIRD-PARTY-NOTICES.md'
)
$ffmpegMinBytes = 20MB

if (-not (Test-Path -LiteralPath $ZipPath -PathType Leaf)) {
    throw "Package not found: $ZipPath"
}

function Read-ZipEntryText([System.IO.Compression.ZipArchiveEntry]$Entry) {
    $reader = New-Object System.IO.StreamReader($Entry.Open())
    try {
        return $reader.ReadToEnd()
    } finally {
        $reader.Dispose()
    }
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
$archive = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $ZipPath))
try {
    $entries = [System.Collections.Generic.Dictionary[string,System.IO.Compression.ZipArchiveEntry]]::new([System.StringComparer]::Ordinal)
    foreach ($entry in $archive.Entries) {
        $entries.Add($entry.FullName, $entry)
    }
    $actual = @($entries.Keys | Sort-Object)

    $expectedSorted = @($expected | Sort-Object)
    if ($actual.Count -ne $expectedSorted.Count -or (Compare-Object -CaseSensitive -ReferenceObject $expectedSorted -DifferenceObject $actual)) {
        throw "Unexpected package contents. Expected: $($expectedSorted -join ', '); actual: $($actual -join ', ')"
    }

    if ($entries['data/'].Length -ne 0) {
        throw "data/ 必须是空目录条目"
    }

    $ffmpeg = $entries['ffmpeg/ffmpeg.exe']
    if ($ffmpeg.Length -lt $ffmpegMinBytes) {
        throw "ffmpeg/ffmpeg.exe 过小: $($ffmpeg.Length) 字节，疑似占位或损坏文件"
    }
    $header = New-Object byte[] 2
    $stream = $ffmpeg.Open()
    try {
        if ($stream.Read($header, 0, 2) -ne 2 -or $header[0] -ne 0x4D -or $header[1] -ne 0x5A) {
            throw "ffmpeg/ffmpeg.exe 不是 PE 可执行文件（缺少 MZ 头）"
        }
    } finally {
        $stream.Dispose()
    }

    $license = Read-ZipEntryText $entries['ffmpeg/LICENSE.txt']
    if ($license -notmatch 'GNU GENERAL PUBLIC LICENSE' -or $license -notmatch 'Version 3') {
        throw "ffmpeg/LICENSE.txt 不是 GPLv3 全文"
    }
    if ($license.Length -lt 30000) {
        throw "ffmpeg/LICENSE.txt 过短: $($license.Length) 字符"
    }

    $notices = Read-ZipEntryText $entries['THIRD-PARTY-NOTICES.md']
    foreach ($required in @('ffmpeg', 'GPLv3', 'Corresponding Source')) {
        if ($notices -notmatch [regex]::Escape($required)) {
            throw "THIRD-PARTY-NOTICES.md 缺少 '$required' 说明"
        }
    }

    Write-Output "Package contents verified: $ZipPath"
} finally {
    $archive.Dispose()
}
