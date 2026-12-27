#!/usr/bin/env bash
# Builds the Android app.
#
#   android.sh            the signed arm64 release, dist/vigil-android-arm64.apk
#   android.sh emulator   a debuggable build, bin/vigil-emulator.apk
#
# Both are arm64. An x86_64 emulator image runs arm64 by translation, and an
# x86_64 build would not start: SQLite's Go libc makes system calls there that
# Android forbids.
#
# Needs a JDK 21 and the Android SDK with NDK r29 (JAVA_HOME, ANDROID_HOME).
# The release key is in ~/.config/vigil-release (see scripts/secrets.sh).
set -euo pipefail
cd "$(dirname "$0")/../.."

export ANDROID_HOME=${ANDROID_HOME:-$HOME/Android/Sdk}
export JAVA_HOME=${JAVA_HOME:-$HOME/Android/jdk}
export PATH=$JAVA_HOME/bin:$PATH:$(go env GOPATH)/bin
jni=build/android/app/src/main/jniLibs
rm -rf "$jni" # Gradle packs whatever is there, so never an older build's

# The emulator's translation of arm64 reports CPU features whose registers it
# then dies on reading, as Go does. So an emulator build, and only that, is
# compiled again by a copy of Go with those reads switched off. The copy is made
# once.
emulator_library() (
    copy=${XDG_CACHE_HOME:-$HOME/.cache}/vigil-emulator-$(go env GOVERSION)
    file=src/internal/cpu/cpu_arm64_hwcap.go
    if [[ ! -x $copy/bin/go ]]; then
        rm -rf "$copy" "$copy.new"
        cp -r "$(go env GOROOT)" "$copy.new"
        chmod -R u+w "$copy.new"
        # Also the hashing and cipher instructions, which it advertises and
        # cannot all run.
        sed -i -E -e 's/if ARM64.HasCPUID \{/if false {/' \
            -e 's/(ARM64.Has(AES|PMULL|SHA1|SHA2|SHA3|SHA512|DIT)) = isSet\(HWCap, hwcap_[A-Z0-9]+\)/\1 = false/' \
            "$copy.new/$file"
        if ! grep -q 'if false {' "$copy.new/$file" || [[ $(grep -c '= false$' "$copy.new/$file") != 7 ]]; then
            echo "this Go no longer has the lines to patch in $file" >&2
            exit 1
        fi
        mv "$copy.new" "$copy"
    fi
    clang=("$ANDROID_HOME"/ndk/29.*/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang)
    GOROOT=$copy GOTOOLCHAIN=local CC=${clang[0]} CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
        "$copy/bin/go" build -buildmode=c-shared -overlay build/android/overlay.json \
        -tags android,debug -buildvcs=false -gcflags=all=-l -o "$jni/arm64-v8a/libwails.so"
)

if [[ ${1:-release} == emulator ]]; then
    wails3 task android:build ARCH=arm64
    emulator_library
    wails3 task android:assemble:apk
    mv bin/vigil.apk bin/vigil-emulator.apk
    exit
fi

dir=${VIGIL_SECRETS_DIR:-$HOME/.config/vigil-release}
for f in android.keystore.b64 android.password; do
    [[ -s $dir/$f ]] || { echo "missing $dir/$f (try: make secrets-pull)" >&2; exit 1; }
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(umask 077; base64 -d "$dir/android.keystore.b64" >"$tmp/release.p12")
export ANDROID_KEYSTORE_FILE=$tmp/release.p12 ANDROID_KEY_ALIAS=vigil
ANDROID_KEYSTORE_PASSWORD=$(cat "$dir/android.password")
export ANDROID_KEYSTORE_PASSWORD ANDROID_KEY_PASSWORD=$ANDROID_KEYSTORE_PASSWORD

wails3 task android:package ARCH=arm64
mkdir -p dist
cp bin/vigil.apk dist/vigil-android-arm64.apk
"$ANDROID_HOME"/build-tools/36.0.0/apksigner verify --print-certs dist/vigil-android-arm64.apk | grep 'SHA-256'
