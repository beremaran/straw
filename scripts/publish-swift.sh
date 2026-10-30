#!/usr/bin/env bash
# Publishes the Swift package in <dir> at <git-ref> to the straw Swift registry
# as straw.<name>. A path dependency on bindings/swift becomes a registry
# dependency on the newest bindings/swift/v* tag, so consumers never need this
# checkout.
# Usage: publish-swift.sh <git-ref> <dir> <name> <version>
set -euo pipefail

ref=$1 dir=$2 name=$3 version=$4
registry=${REGISTRY_URL:-https://git.kwilabs.net/api/packages/straw}
root=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

git -C "$root" archive "$ref" "$dir" | tar -x -C "$work"
manifest=$work/$dir/Package.swift
if grep -q '\.package(path: "../../bindings/swift")' "$manifest"; then
  protos=$(git -C "$root" tag -l 'bindings/swift/v*' --sort=-v:refname | head -1)
  test -n "$protos" || { echo "no bindings/swift/v* tag to depend on" >&2; exit 1; }
  sed -i \
    -e "s|\.package(path: \"../../bindings/swift\")|.package(id: \"straw.straw-protos-swift\", exact: \"${protos##*/v}\")|" \
    -e 's|package: "swift"|package: "straw.straw-protos-swift"|' \
    "$manifest"
fi
mv "$work/$dir" "$work/$name"
(cd "$work" && zip -qrX "$work/source.zip" "$name")

status=$(curl -s -o "$work/response" -w '%{http_code}' -u "$PACKAGES_USER:$PACKAGES_TOKEN" \
  -X PUT -H 'Accept: application/vnd.swift.registry.v1+json' \
  -F "source-archive=@$work/source.zip" "$registry/swift/straw/$name/$version")
case "$status" in
  201) echo "published straw.$name $version" ;;
  409) echo "straw.$name $version is already published" ;;
  *) echo "upload failed ($status): $(cat "$work/response")" >&2; exit 1 ;;
esac
