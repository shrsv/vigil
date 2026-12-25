#!/bin/bash
# Installs the pinned build tools on a Linux/WSL dev machine.
set -euo pipefail
cd "$(dirname "$0")/.."
source versions.env
echo "==> Installing wails3 ${WAILS_VERSION}"
go install "github.com/wailsapp/wails/v3/cmd/wails3@${WAILS_VERSION}"
command -v makensis >/dev/null || echo "Missing makensis (for installers): sudo apt install nsis"
command -v node >/dev/null || echo "Missing node ${NODE_VERSION}"
(cd frontend && npm ci)
