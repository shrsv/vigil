#!/bin/bash
# Builds dist-linux/vigil-linux-amd64.AppImage. Run it on the oldest distro the
# AppImage should support (Ubuntu 22.04: CI, or scripts/release/linux-docker.sh).
# GTK 3 and WebKitGTK 4.1 are used because 22.04 and Debian 12 both have them.
set -euo pipefail
cd "$(dirname "$0")/../.."

export APPIMAGE_EXTRACT_AND_RUN=1 # works where FUSE does not, as in a container

(cd frontend && npm ci --no-audit --no-fund >/dev/null)
wails3 generate bindings -ts >/dev/null
(cd frontend && npm run build >/dev/null)

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
# VIGIL_SELF_UPDATE=off makes a build of local changes that no release replaces.
ldflags="-w -s"
if [ "${VIGIL_SELF_UPDATE:-on}" = off ]; then ldflags="$ldflags -X main.selfUpdate=off"; fi
CGO_ENABLED=1 go build -tags production,gtk3 -trimpath -buildvcs=false -ldflags="$ldflags" -o "$work/vigil" .
cp build/linux/icons/256x256.png "$work/vigil.png"

mkdir -p "$work/out"
wails3 generate appimage -binary "$work/vigil" -icon "$work/vigil.png" \
    -desktopfile build/linux/vigil.desktop -outputdir "$work/out" -builddir "$work/build"

rm -rf dist-linux
mkdir -p dist-linux
mv "$work"/out/*.AppImage dist-linux/vigil-linux-amd64.AppImage
chmod +x dist-linux/vigil-linux-amd64.AppImage
ls -l dist-linux
