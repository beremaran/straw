#!/usr/bin/env bash
# Installs uv, buf, and golangci-lint at the versions in .tool-versions from direct release
# URLs. The setup actions query the GitHub API, which rate-limits the shared
# runner address, and setup-python has no builds for the Debian image behind
# the docker label. uv downloads the Python each project asks for.
set -euo pipefail

ci=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
version() { awk -v t="$1" '$1 == t { print $2 }' "$ci/../../.tool-versions"; }
uv_version=$(version uv)
buf_version=$(version buf)
lint_version=$(version golangci-lint)
bin=$HOME/.local/bin
mkdir -p "$bin"

curl -fsSL "https://github.com/astral-sh/uv/releases/download/$uv_version/uv-x86_64-unknown-linux-gnu.tar.gz" |
  tar -xz -C "$bin" --strip-components=1
curl -fsSL -o "$bin/buf" "https://github.com/bufbuild/buf/releases/download/v$buf_version/buf-Linux-x86_64"
chmod 0755 "$bin/buf"
lint_dir=golangci-lint-$lint_version-linux-amd64
curl -fsSL "https://github.com/golangci/golangci-lint/releases/download/v$lint_version/$lint_dir.tar.gz" |
  tar -xz -C "$bin" --strip-components=1 "$lint_dir/golangci-lint"

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
"$bin/golangci-lint" version --short
