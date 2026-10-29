#!/usr/bin/env bash
# Installs pinned uv and buf from direct download URLs. The setup actions query
# the GitHub API, which rate-limits the shared runner address, and setup-python
# has no builds for the Debian image behind the docker label. uv downloads the
# Python each project asks for.
set -euo pipefail

uv_version=0.8.22
buf_version=1.50.0
bin=$HOME/.local/bin
mkdir -p "$bin"

curl -fsSL "https://astral.sh/uv/$uv_version/install.sh" | UV_INSTALL_DIR="$bin" UV_NO_MODIFY_PATH=1 sh >/dev/null
curl -fsSL -o "$bin/buf" "https://github.com/bufbuild/buf/releases/download/v$buf_version/buf-Linux-x86_64"
chmod +x "$bin/buf"

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
