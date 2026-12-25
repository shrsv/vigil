#!/bin/sh
# Installs the latest Vigil AppImage for the current user (no root needed).
#   curl -fsSL https://raw.githubusercontent.com/shrsv/vigil/main/scripts/install.sh | sh
# Options:  ... | sh -s -- --autostart    also start Vigil at login
#           ... | sh -s -- --uninstall    remove Vigil (entries are kept)
# Set VIGIL_VERSION=vX.Y.Z to install a specific version.
set -eu

repo=shrsv/vigil
asset=vigil-linux-amd64.AppImage
data="${XDG_DATA_HOME:-$HOME/.local/share}"
dir="$data/vigil" # must stay writable, so Vigil can update itself
app="$dir/Vigil.AppImage"
menu="$data/applications/vigil.desktop"
icon="$data/icons/hicolor/256x256/apps/vigil.png"
autostart="${XDG_CONFIG_HOME:-$HOME/.config}/autostart/vigil.desktop"
desktop="$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")"

say() { printf '%s\n' "$*"; }
die() { printf 'vigil install: %s\n' "$*" >&2; exit 1; }

entry() { # $1 = extra arguments
    printf '[Desktop Entry]\nType=Application\nName=Vigil\nComment=Record what you did, every slot of the day\n'
    printf 'Exec="%s"%s\nIcon=%s\nCategories=Utility;\nTerminal=false\n' "$app" "$1" "$icon"
}

main() {
    enable_autostart=
    for arg in "$@"; do
        case "$arg" in
        --autostart) enable_autostart=1 ;;
        --uninstall)
            rm -f "$app" "$menu" "$icon" "$autostart" "$desktop/vigil.desktop"
            rmdir "$dir" 2>/dev/null || true
            say "Vigil is removed. Your entries are still in ~/.config/Vigil."
            return
            ;;
        *) die "unknown option $arg" ;;
        esac
    done

    [ "$(uname -s)" = Linux ] || die "this installer is for Linux"
    [ "$(uname -m)" = x86_64 ] || die "only x86_64 builds are published so far"
    command -v curl >/dev/null || die "curl is required"
    command -v sha256sum >/dev/null || die "sha256sum is required"

    base="${VIGIL_DOWNLOAD:-}"
    if [ -z "$base" ]; then
        if [ -n "${VIGIL_VERSION:-}" ]; then
            base="https://github.com/$repo/releases/download/$VIGIL_VERSION"
        else
            base="https://github.com/$repo/releases/latest/download"
        fi
    fi

    mkdir -p "$dir" "$(dirname "$menu")" "$(dirname "$icon")"
    tmp="$(mktemp -d "$dir/install.XXXXXX")"
    trap 'rm -rf "$tmp"' EXIT

    say "Downloading Vigil..."
    curl -fL --progress-bar -o "$tmp/$asset" "$base/$asset"
    curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"
    (cd "$tmp" && grep " [ *]\{0,1\}$asset\$" checksums.txt | sha256sum -c - >/dev/null) ||
        die "checksum mismatch; not installing"
    chmod +x "$tmp/$asset"

    # The icon comes out of the AppImage itself. A failure only loses the picture.
    (cd "$tmp" && "./$asset" --appimage-extract vigil.png >/dev/null 2>&1 &&
        "./$asset" --appimage-extract .DirIcon >/dev/null 2>&1 &&
        cp -L squashfs-root/.DirIcon "$icon") || say "note: could not extract the icon"
    mv -f "$tmp/$asset" "$app"

    entry "" >"$menu"
    update-desktop-database "$(dirname "$menu")" >/dev/null 2>&1 || true
    if [ -d "$desktop" ]; then
        cp "$menu" "$desktop/vigil.desktop"
        chmod +x "$desktop/vigil.desktop"
        gio set "$desktop/vigil.desktop" metadata::trusted true >/dev/null 2>&1 || true # GNOME
    fi
    if [ -n "$enable_autostart" ]; then
        mkdir -p "$(dirname "$autostart")"
        entry " --hidden" >"$autostart"
    fi

    say "Vigil is installed: $app"
    if ! command -v fusermount >/dev/null && ! command -v fusermount3 >/dev/null; then
        say "AppImages need FUSE. Install it (Debian/Ubuntu: sudo apt install fuse3), then start Vigil from your app menu."
    elif [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; then
        nohup "$app" >/dev/null 2>&1 &
        say "It is running. Turn on 'Start at login' in Settings if you did not pass --autostart."
    fi
}

# Everything runs from here, so a cut-off download cannot run half a script.
main "$@"
