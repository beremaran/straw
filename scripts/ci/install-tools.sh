#!/usr/bin/env bash
# Installs the pinned tools from .tool-versions using direct release URLs. The
# setup actions query the GitHub API, which rate-limits the shared runner
# address, and setup-python has no builds for the Debian image behind the
# docker label. uv downloads the Python each project asks for.
#
# Bindings generate from a descriptor set that buf builds locally, then protoc
# renders with the exact plugin versions pinned here. No remote plugin runs, so
# generation is deterministic and does not depend on the Buf Schema Registry.
set -euo pipefail

ci=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
version() { awk -v t="$1" '$1 == t { print $2 }' "$ci/../../.tool-versions"; }
uv_version=$(version uv)
buf_version=$(version buf)
protoc_version=$(version protoc)
protoc_gen_go_version=$(version protoc-gen-go)
lint_version=$(version golangci-lint)
bin=$HOME/.local/bin
mkdir -p "$bin"

# Skips a tool whose installed binary already reports the pinned version. The
# CI cache restores $bin under a key built from .tool-versions, so a cache hit
# skips every download.
pinned() { # pinned <tool> <version> <version flags...>
  local out
  out=$("$bin/$1" "${@:3}" 2>/dev/null) || return 1
  [[ $out == *"$2"* ]]
}

pinned uv "$uv_version" --version || {
  curl -fsSL "https://github.com/astral-sh/uv/releases/download/$uv_version/uv-x86_64-unknown-linux-gnu.tar.gz" |
    tar -xz -C "$bin" --strip-components=1
}
pinned buf "$buf_version" --version || {
  curl -fsSL -o "$bin/buf" "https://github.com/bufbuild/buf/releases/download/v$buf_version/buf-Linux-x86_64"
  chmod 0755 "$bin/buf"
}
pinned protoc "$protoc_version" --version || {
  protoc_dir=$(mktemp -d)
  curl -fsSL -o "$protoc_dir/protoc.zip" \
    "https://github.com/protocolbuffers/protobuf/releases/download/v$protoc_version/protoc-$protoc_version-linux-x86_64.zip"
  python3 -m zipfile -e "$protoc_dir/protoc.zip" "$protoc_dir"
  install -m 0755 "$protoc_dir/bin/protoc" "$bin/protoc"
  rm -rf "$protoc_dir"
}
pinned protoc-gen-go "$protoc_gen_go_version" --version ||
  GOBIN="$bin" go install "google.golang.org/protobuf/cmd/protoc-gen-go@v$protoc_gen_go_version"
pinned golangci-lint "$lint_version" version --short || {
  lint_dir=golangci-lint-$lint_version-linux-amd64
  curl -fsSL "https://github.com/golangci/golangci-lint/releases/download/v$lint_version/$lint_dir.tar.gz" |
    tar -xz -C "$bin" --strip-components=1 "$lint_dir/golangci-lint"
}

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
"$bin/protoc" --version
"$bin/protoc-gen-go" --version
"$bin/golangci-lint" version --short
