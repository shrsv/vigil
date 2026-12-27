#!/usr/bin/env bash
# Writes dist/manifest-android.json, the signed list the phone app checks for
# updates. Needs the APK in dist/ and the private update key in VIGIL_UPDATE_KEY.
set -euo pipefail
cd "$(dirname "$0")/../.."

version="$(tr -d '[:space:]' < VERSION)"
repo="${GITHUB_REPOSITORY:-shrsv/vigil}"
out=dist/manifest-android.json

wails3 updater manifest -version "$version" -key "$VIGIL_UPDATE_KEY" \
    -notes-file "docs/releases/v${version}.md" \
    -url-prefix "https://github.com/${repo}/releases/download/v${version}/" \
    -output "$out" dist/vigil-android-arm64.apk
# wails3 does not know .apk, and an entry without a platform would also be
# offered to the desktop apps.
jq '.artifacts[] |= (.platform = "android" | .arch = "arm64")' "$out" >"$out.new"
mv "$out.new" "$out"
wails3 updater verify -manifest "$out" -publickey build/update_public_key.pub
