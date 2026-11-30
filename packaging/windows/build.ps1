param([switch]$Installer)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Push-Location $root
try {
    cargo build --workspace --locked --release
    if ($LASTEXITCODE -ne 0) { throw 'Cargo build failed' }
    $out = Join-Path $root 'dist/windows'
    $app = Join-Path $out 'MKSign-preview'
    New-Item -ItemType Directory -Path $app -Force | Out-Null
    foreach ($name in @('mksign', 'mksign-gui', 'mksign-broker', 'mksign-pkcs11-worker')) {
        Copy-Item "target/release/$name.exe" $app -Force
    }
    Copy-Item -Path @('README.md', 'docs/THIRD-PARTY.md') -Destination $app -Force
    Copy-Item crates/mksign-gui/ui/fonts/NOTICE.txt (Join-Path $app "Noto-Sans-NOTICE.txt") -Force
    Compress-Archive -Path $app -DestinationPath (Join-Path $out 'MKSign-preview-windows-x86_64.zip') -Force
    if ($Installer) {
        if (-not $env:MKSIGN_ISCC -or -not $env:MKSIGN_ISCC_SHA256) {
            throw 'Supply an approved Inno Setup compiler and its pinned SHA-256.'
        }
        if ((Get-FileHash $env:MKSIGN_ISCC -Algorithm SHA256).Hash -ne $env:MKSIGN_ISCC_SHA256) {
            throw 'Inno Setup compiler hash mismatch'
        }
        & $env:MKSIGN_ISCC (Join-Path $PSScriptRoot 'mksign.iss')
        if ($LASTEXITCODE -ne 0) { throw 'Installer build failed' }
    }
} finally {
    Pop-Location
}
