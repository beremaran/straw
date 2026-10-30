#!/usr/bin/env bash
set -euo pipefail

workspace=$(mktemp -d)
cleanup() {
  # Go and uv may create read-only cache entries under the isolated HOME.
  # Make the temporary workspace writable before removing it on exit.
  chmod -R u+w "$workspace" 2>/dev/null || true
  rm -rf "$workspace"
}
trap cleanup EXIT
export HOME="$workspace/home"
mkdir -p "$HOME"
export GIT_CONFIG_GLOBAL=/dev/null
export GIT_CONFIG_NOSYSTEM=1
export GIT_TERMINAL_PROMPT=0
unset GOPRIVATE GONOSUMDB GOPROXY UV_INDEX UV_EXTRA_INDEX_URL GH_TOKEN GITHUB_TOKEN

ref=${CLEAN_ROOM_REF:-main}
git -c credential.helper= clone --quiet --depth 1 --branch "$ref" https://git.kwilabs.net/straw/straw-monorepo.git "$workspace/straw-monorepo" </dev/null
cd "$workspace/straw-monorepo"
uv sync --frozen --refresh
make check
