# aniterm installer for Windows (PowerShell 5.1+ or PowerShell 7).
#   irm https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.ps1 | iex
#
# Downloads the release zip, checks its SHA-256 against checksums.txt, installs
# aniterm.exe under %LOCALAPPDATA%\Programs\aniterm, adds that folder to your user
# PATH, then runs `aniterm install` to add the PowerShell hook.

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$Repo = if ($env:ANITERM_REPO) { $env:ANITERM_REPO } else { 'debarjunthakur/aniterm' }
$Version = if ($env:ANITERM_VERSION) { $env:ANITERM_VERSION } else { 'latest' }

$arch = if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
} else {
    throw 'aniterm needs a 64-bit version of Windows.'
}

$asset = "aniterm_windows_$arch.zip"
$base = if ($env:ANITERM_BASE_URL) {
    $env:ANITERM_BASE_URL
} elseif ($Version -eq 'latest') {
    "https://github.com/$Repo/releases/latest/download"
} else {
    "https://github.com/$Repo/releases/download/$Version"
}

$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("aniterm-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
    Write-Host "Downloading $asset"
    Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $tmp $asset) -UseBasicParsing
    Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt') -UseBasicParsing

    $line = Get-Content (Join-Path $tmp 'checksums.txt') | Where-Object { $_ -match "\s$([regex]::Escape($asset))$" }
    if (-not $line) { throw "no checksum listed for $asset" }
    $expected = ($line -split '\s+')[0].ToLower()
    $actual = (Get-FileHash -Algorithm SHA256 -Path (Join-Path $tmp $asset)).Hash.ToLower()
    if ($expected -ne $actual) { throw "checksum mismatch for $asset; refusing to install" }

    Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath $tmp -Force
    $installDir = Join-Path $env:LOCALAPPDATA 'Programs\aniterm'
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item -Path (Join-Path $tmp 'aniterm.exe') -Destination (Join-Path $installDir 'aniterm.exe') -Force
    Write-Host "Installed $installDir\aniterm.exe"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not (($userPath -split ';') -contains $installDir)) {
        [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $installDir).TrimStart(';'), 'User')
        Write-Host "Added $installDir to your user PATH (new terminals will see it)."
    }

    & (Join-Path $installDir 'aniterm.exe') install
    Write-Host ''
    Write-Host 'Done. Open a new PowerShell window to see aniterm. Try: aniterm styles'
}
finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
