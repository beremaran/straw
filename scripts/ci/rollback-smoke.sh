#!/usr/bin/env bash
set -euo pipefail

previous_tag=${PREVIOUS_TAG:-server/v0.4.0}
root=$(git rev-parse --show-toplevel)
cd "$root"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

build_set() {
  local label=$1 src=$2 out=$3 command
  mkdir -p "$out"
  for command in control egress straw; do
    if [[ "$command" == straw ]]; then bin=straw; else bin="straw-$command"; fi
    (cd "$src/server" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
      -o "$out/$bin" "./cmd/$command")
  done
  (cd "$out" && sha256sum -- straw-control straw-egress straw > SHA256SUMS)
  (cd "$out" && sha256sum -c SHA256SUMS)
  echo "$label build verified in $out"
}

echo "building current binaries from $root"
build_set "current" "$root" "$work/current"

echo "extracting $previous_tag and building previous binaries"
mkdir -p "$work/previous-src"
git archive "$previous_tag" | tar -x -C "$work/previous-src"
build_set "previous ($previous_tag)" "$work/previous-src" "$work/previous"

install_set() {
  local out=$1
  rm -rf "$work/install"
  mkdir -p "$work/install"
  cp "$out/straw-control" "$out/straw-egress" "$out/straw" "$work/install/"
}

echo "installing current binaries"
install_set "$work/current"
"$work/install/straw" help >/dev/null
echo "current binaries run"

echo "rolling back to $previous_tag"
install_set "$work/previous"
for command in control egress straw; do
  if [[ "$command" == straw ]]; then bin=straw; else bin="straw-$command"; fi
  cmp "$work/install/$bin" "$work/previous/$bin"
done
(cd "$work/previous" && sha256sum -c SHA256SUMS)
echo "rolled-back binaries match the previous release checksums"

printf '{"config_version": "v2", "control": {}}' > "$work/bad.json"
if "$work/install/straw-control" -config "$work/bad.json" >"$work/rolled-back.log" 2>&1; then
  echo "rolled-back control accepted a v2 config, expected failure" >&2
  exit 1
fi
grep -q "config_version" "$work/rolled-back.log"
echo "rolled-back control rejects a non-v1 config_version"

echo "rollback smoke passed: $previous_tag -> HEAD -> $previous_tag"
