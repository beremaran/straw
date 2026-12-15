#!/usr/bin/env bash
set -euo pipefail

ci=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
version() { awk -v t="$1" '$1 == t { print $2 }' "$ci/../../.tool-versions"; }
uv_version=$(version uv)
buf_version=$(version buf)
protoc_version=$(version protoc)
protoc_gen_go_version=$(version protoc-gen-go)
lint_version=$(version golangci-lint)
shellcheck_version=$(version shellcheck)
go_version=$(version golang)
bin=$HOME/.local/bin
mkdir -p "$bin"
export PATH="$bin:$PATH"

os=$(uname -s)
arch=$(uname -m)
case "$os/$arch" in
  Darwin/arm64)   uv_asset=uv-aarch64-apple-darwin.tar.gz;    buf_asset=buf-Darwin-arm64;     protoc_asset=protoc-$protoc_version-osx-aarch_64.zip; shellcheck_asset=shellcheck-v$shellcheck_version.darwin.aarch64.tar.gz; goarch=darwin-arm64 ;;
  Darwin/x86_64)  uv_asset=uv-x86_64-apple-darwin.tar.gz;     buf_asset=buf-Darwin-x86_64;    protoc_asset=protoc-$protoc_version-osx-x86_64.zip;  shellcheck_asset=shellcheck-v$shellcheck_version.darwin.x86_64.tar.gz; goarch=darwin-amd64 ;;
  Linux/x86_64)   uv_asset=uv-x86_64-unknown-linux-gnu.tar.gz; buf_asset=buf-Linux-x86_64;    protoc_asset=protoc-$protoc_version-linux-x86_64.zip; shellcheck_asset=shellcheck-v$shellcheck_version.linux.x86_64.tar.gz; goarch=linux-amd64 ;;
  *) echo "install-tools: unsupported platform $os/$arch" >&2; exit 1 ;;
esac

pinned() {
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
if command -v go >/dev/null 2>&1 && [[ $(go version 2>/dev/null) == *"$go_version"* ]]; then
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
pinned shellcheck "$shellcheck_version" --version || {
  curl -fsSL "https://github.com/koalaman/shellcheck/releases/download/v$shellcheck_version/$shellcheck_asset" |
    tar -xz -C "$bin" --strip-components=1 "shellcheck-v$shellcheck_version/shellcheck"
}

echo "$bin" >> "${GITHUB_PATH:-/dev/null}"
"$bin/uv" --version
"$bin/buf" --version
"$bin/protoc" --version
"$bin/protoc-gen-go" --version
"$bin/golangci-lint" version --short
"$bin/shellcheck" --version
if command -v go >/dev/null 2>&1 && [[ $(go version 2>/dev/null) == *"$go_version"* ]]; then
  go version
else
  "$bin/go" version
fi
