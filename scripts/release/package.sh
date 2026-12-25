#!/bin/bash
# Builds the Windows release files into dist/. Runs on the CI Windows runner
# (Git Bash) and on Linux/WSL for local test installers.
#
# Usage: scripts/release/package.sh
# If VIGIL_UPDATE_KEY points at the private key, a signed update manifest is
# written too.
set -euo pipefail
cd "$(dirname "$0")/../.."

VERSION="$(tr -d '[:space:]' < VERSION)"
NUMERIC="${VERSION%%-*}" # Windows version resources cannot hold "-beta.1"
REPO="${GITHUB_REPOSITORY:-shrsv/vigil}"

# Stamp the version into the Windows metadata for this build only.
backup="$(mktemp -d)"
cp build/windows/info.json build/windows/nsis/wails_tools.nsh "$backup/"
trap 'cp "$backup/info.json" build/windows/; cp "$backup/wails_tools.nsh" build/windows/nsis/; rm -rf "$backup"' EXIT
sed -i -E "s/(\"(file_version|product_version|FileVersion|ProductVersion)\": \")[^\"]*/\1${NUMERIC}/" build/windows/info.json
sed -i -E "s/(define INFO_PRODUCTVERSION \")[^\"]*/\1${NUMERIC}/" build/windows/nsis/wails_tools.nsh

wails3 task windows:package ARCH=amd64 INSTALL_SCOPE=user

rm -rf dist
mkdir -p dist
cp bin/vigil.exe dist/vigil-windows-amd64.exe
cp bin/vigil-amd64-installer.exe dist/vigil-setup-windows-amd64.exe

if [ -n "${VIGIL_UPDATE_KEY:-}" ]; then
    NOTES="docs/releases/v${VERSION}.md"
    wails3 updater manifest -version "$VERSION" -key "$VIGIL_UPDATE_KEY" \
        -notes-file "$NOTES" \
        -url-prefix "https://github.com/${REPO}/releases/download/v${VERSION}/" \
        -output dist/manifest.json dist/vigil-windows-amd64.exe
    # Fails if the signing key does not match the public key built into the app,
    # which would leave installed copies unable to update.
    wails3 updater verify -manifest dist/manifest.json -publickey build/update_public_key.pub
fi

(cd dist && sha256sum vigil-*.exe > checksums.txt)
ls -l dist
