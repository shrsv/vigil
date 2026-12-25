#!/bin/bash
# Builds the AppImage in a container, on any machine with Docker.
set -euo pipefail
cd "$(dirname "$0")/../.."
. ./versions.env
docker build -q -t vigil-linux-build \
    --build-arg GO_VERSION="$(awk '$1 == "go" { print $2 }' go.mod)" \
    --build-arg NODE_VERSION="$NODE_VERSION" --build-arg WAILS_VERSION="$WAILS_VERSION" \
    build/linux/docker
# A separate node_modules keeps the host's untouched.
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e VIGIL_SELF_UPDATE -v "$PWD:/src" \
    --tmpfs /src/frontend/node_modules:exec,uid="$(id -u)",gid="$(id -g)" -w /src \
    vigil-linux-build ./scripts/release/package-linux.sh
