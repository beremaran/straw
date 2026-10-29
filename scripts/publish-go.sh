#!/usr/bin/env bash
# Publishes the Go module in <dir> at <git-ref> to the straw Go registry.
# Usage: publish-go.sh <git-ref> <dir> <version>
set -euo pipefail

ref=$1 dir=$2 version=$3
registry=${REGISTRY_URL:-https://git.kwilabs.net/api/packages/straw}
root=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

git -C "$root" archive "$ref" "$dir" | tar -x -C "$work"
(cd "$root/scripts/gomodzip" && GOWORK=off go build -o "$work/gomodzip" .)
"$work/gomodzip" "$work/$dir" "$version" "$work/module.zip"

status=$(curl -s -o "$work/response" -w '%{http_code}' -u "$PACKAGES_USER:$PACKAGES_TOKEN" \
  -X PUT --upload-file "$work/module.zip" "$registry/go/upload")
case "$status" in
  201) echo "published $dir $version" ;;
  409) echo "$dir $version is already published" ;;
  *) echo "upload failed ($status): $(cat "$work/response")" >&2; exit 1 ;;
esac
