# Installs the latest Vigil release for the current user (no admin needed).
#   irm https://raw.githubusercontent.com/shrsv/vigil/main/scripts/install.ps1 | iex
# Set $env:VIGIL_VERSION = "vX.Y.Z" first to install a specific version.
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
$repo = "shrsv/vigil"
$setup = "vigil-setup-windows-amd64.exe"

$tag = $env:VIGIL_VERSION
if (-not $tag) {
    $tag = (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest").tag_name
}
$base = "https://github.com/$repo/releases/download/$tag"
$dir = Join-Path $env:TEMP "vigil-install-$([guid]::NewGuid())"
New-Item -ItemType Directory $dir | Out-Null
try {
    Write-Host "Downloading Vigil $tag..."
    Invoke-WebRequest "$base/$setup" -OutFile "$dir\$setup"
    Invoke-WebRequest "$base/checksums.txt" -OutFile "$dir\checksums.txt"

    $line = Get-Content "$dir\checksums.txt" | Where-Object { $_ -match "\s\*?$([regex]::Escape($setup))$" }
    if (-not $line) { throw "No checksum published for $setup" }
    $expected = ($line -split "\s+")[0]
    $actual = (Get-FileHash "$dir\$setup" -Algorithm SHA256).Hash
    if ($actual -ne $expected) { throw "Checksum mismatch; not installing." }

    Write-Host "Installing..."
    Start-Process "$dir\$setup" -ArgumentList "/S" -Wait
    $app = "$env:LOCALAPPDATA\Programs\Vigil\vigil-app.exe"
    if (-not (Test-Path $app)) { $app = "$env:LOCALAPPDATA\Programs\Vigil\vigil.exe" } # 0.0.6 and earlier
    Start-Process $app
    Write-Host "Vigil $tag is installed and running (look in the tray)."
} finally {
    Remove-Item $dir -Recurse -Force -ErrorAction SilentlyContinue
}
