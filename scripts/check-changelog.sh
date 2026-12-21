#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

missing=0
while IFS= read -r tag; do
  [[ -n "$tag" ]] || continue
  if ! grep -qF -- "$tag" CHANGELOG.md; then
    echo "CHANGELOG.md does not mention $tag" >&2
    missing=1
  fi
done < <(git tag --list 'server/v*' 'bindings/go/v*' 'sdks/go/v*' 'sdks/python/v*' 'bindings/python/v*')

if (( missing )); then
  echo "add an entry for each missing tag to CHANGELOG.md" >&2
  exit 1
fi
echo "CHANGELOG.md mentions every tracked component tag"
