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
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$bin"

uv_name=uv-$uv_version-x86_64-unknown-linux-gnu.tar.gz
"$ci/fetch-verified.sh" "https://github.com/astral-sh/uv/releases/download/$uv_version/uv-x86_64-unknown-linux-gnu.tar.gz" "$uv_name" "$work"
tar -xzf "$work/$uv_name" -C "$bin" --strip-components=1

buf_name=buf-$buf_version-Linux-x86_64
"$ci/fetch-verified.sh" "https://github.com/bufbuild/buf/releases/download/v$buf_version/buf-Linux-x86_64" "$buf_name" "$work"
install -m 0755 "$work/$buf_name" "$bin/buf"

lint_name=golangci-lint-$lint_version-linux-amd64.tar.gz
"$ci/fetch-verified.sh" "https://github.com/golangci/golangci-lint/releases/download/v$lint_version/$lint_name" "$lint_name" "$work"
tar -xzf "$work/$lint_name" -C "$bin" --strip-components=1 "golangci-lint-$lint_version-linux-amd64/golangci-lint"

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
"$bin/golangci-lint" version --short
