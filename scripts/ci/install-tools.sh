#!/usr/bin/env bash
# Installs the pinned tools from .tool-versions using direct release URLs. The
# setup actions query the GitHub API, which rate-limits the shared runner
# address, and setup-python has no builds for the Debian image behind the
# docker label. uv downloads the Python each project asks for.
#
# Bindings generate from a descriptor set that buf builds locally, then protoc
# renders with the exact plugin versions pinned here. No remote plugin runs, so
# generation is deterministic and does not depend on the Buf Schema Registry.
#
# Works on Linux x86_64 (CI) and macOS arm64/amd64 (local). Asset names differ
# per platform, so they are selected once from uname below; the Go bootstrap
# covers local machines where nothing else installs Go.
set -euo pipefail

ci=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
version() { awk -v t="$1" '$1 == t { print $2 }' "$ci/../../.tool-versions"; }
uv_version=$(version uv)
buf_version=$(version buf)
protoc_version=$(version protoc)
protoc_gen_go_version=$(version protoc-gen-go)
lint_version=$(version golangci-lint)
go_version=$(version golang)
bin=$HOME/.local/bin
mkdir -p "$bin"
# Put $bin first so freshly installed tools (and the bootstrapped go) are
# resolvable by name for the rest of this run.
export PATH="$bin:$PATH"

# Asset names differ per platform; pick them once from uname. The Linux x86_64
# values are the original CI URLs, unchanged. $goarch is shared by Go and
# golangci-lint (both name builds linux-amd64 / darwin-{arm,amd}64).
os=$(uname -s)
arch=$(uname -m)
case "$os/$arch" in
  Darwin/arm64)   uv_asset=uv-aarch64-apple-darwin.tar.gz;    buf_asset=buf-Darwin-arm64;     protoc_asset=protoc-$protoc_version-osx-aarch_64.zip; goarch=darwin-arm64 ;;
  Darwin/x86_64)  uv_asset=uv-x86_64-apple-darwin.tar.gz;     buf_asset=buf-Darwin-x86_64;    protoc_asset=protoc-$protoc_version-osx-x86_64.zip;  goarch=darwin-amd64 ;;
  Linux/x86_64)   uv_asset=uv-x86_64-unknown-linux-gnu.tar.gz; buf_asset=buf-Linux-x86_64;    protoc_asset=protoc-$protoc_version-linux-x86_64.zip; goarch=linux-amd64 ;;
  *) echo "install-tools: unsupported platform $os/$arch" >&2; exit 1 ;;
esac

# Skips a tool whose installed binary already reports the pinned version. The
# CI cache restores $bin under a key built from .tool-versions, so a cache hit
# skips every download.
pinned() { # pinned <tool> <version> <version flags...>
  local out
  out=$("$bin/$1" "${@:3}" 2>/dev/null) || return 1
  [[ $out == *"$2"* ]]
}

pinned uv "$uv_version" --version || {
  curl -fsSL "https://github.com/astral-sh/uv/releases/download/$uv_version/$uv_asset" |
    tar -xz -C "$bin" --strip-components=1
}
pinned buf "$buf_version" --version || {
  curl -fsSL -o "$bin/buf" "https://github.com/bufbuild/buf/releases/download/v$buf_version/$buf_asset"
  chmod 0755 "$bin/buf"
}
pinned protoc "$protoc_version" --version || {
  protoc_dir=$(mktemp -d)
  curl -fsSL -o "$protoc_dir/protoc.zip" \
    "https://github.com/protocolbuffers/protobuf/releases/download/v$protoc_version/$protoc_asset"
  python3 -m zipfile -e "$protoc_dir/protoc.zip" "$protoc_dir"
  install -m 0755 "$protoc_dir/bin/protoc" "$bin/protoc"
  rm -rf "$protoc_dir"
}
if [[ -z "$go_version" ]]; then
  echo "install-tools: .tool-versions is missing the golang pin — cannot bootstrap Go" >&2
  exit 1
fi
# Go is not on a release-URL path: CI gets it from setup-go, but locally nothing
# installs it. When a pinned Go is already on PATH (e.g. setup-go, or a previous
# bootstrap), treat it as authoritative — no download, no symlink churn; the
# final smoke resolves go via PATH. Otherwise bootstrap the pinned toolchain:
# the tarball's top-level dir is go/, so extract without stripping (GOROOT
# resolves through the symlink into $bin). A failed fetch leaves no dangling
# symlink behind.
if command -v go >/dev/null 2>&1 && go version 2>/dev/null | grep -q "$go_version"; then
  :
else
  [[ -L "$bin/go" && ! -e "$bin/go" ]] && rm -f "$bin/go" "$bin/gofmt"
  toolchains=$HOME/.local/share/toolchains
  mkdir -p "$toolchains"
  staging=$(mktemp -d)
  curl -fsSL "https://go.dev/dl/go$go_version.$goarch.tar.gz" | tar -xz -C "$staging"
  rm -rf "$toolchains/go"
  mv "$staging/go" "$toolchains/go"
  rm -rf "$staging"
  ln -sf "$toolchains/go/bin/go" "$bin/go"
  ln -sf "$toolchains/go/bin/gofmt" "$bin/gofmt"
fi
pinned protoc-gen-go "$protoc_gen_go_version" --version ||
  GOBIN="$bin" go install "google.golang.org/protobuf/cmd/protoc-gen-go@v$protoc_gen_go_version"
pinned golangci-lint "$lint_version" version --short || {
  lint_dir=golangci-lint-$lint_version-$goarch
  curl -fsSL "https://github.com/golangci/golangci-lint/releases/download/v$lint_version/$lint_dir.tar.gz" |
    tar -xz -C "$bin" --strip-components=1 "$lint_dir/golangci-lint"
}

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
"$bin/protoc" --version
"$bin/protoc-gen-go" --version
"$bin/golangci-lint" version --short
# Go: PATH wins when a pinned Go is already present (e.g. CI setup-go); else
# $bin/go is the bootstrapped toolchain symlink.
if command -v go >/dev/null 2>&1 && go version 2>/dev/null | grep -q "$go_version"; then
  go version
else
  "$bin/go" version
fi
