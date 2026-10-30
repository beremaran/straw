#!/usr/bin/env bash
# Prints which CI groups a change touches, as <group>=true|false lines for
# $GITHUB_OUTPUT. Without a usable base commit, every group runs.
# Usage: changed.sh <base-sha>
set -euo pipefail

base=${1:-}
if [ -n "$base" ] && ! [[ "$base" =~ ^0+$ ]] && git cat-file -e "$base^{commit}" 2>/dev/null; then
  files=$(git diff --name-only "$base" HEAD)
else
  files=ALL
fi

shared='^(\.forgejo/workflows/ci\.yml|\.tool-versions|scripts/ci/)'
declare -A groups=(
  [straw]="$shared|^(proto|bindings|sdks|server)/|^(go\.work|go\.work\.sum|pyproject\.toml|uv\.lock|\.python-version|Makefile|\.golangci\.yml)$|^scripts/"
  [harvester]="$shared|^tools/harvester/"
  [playwright]="$shared|^tools/playwright_stealth/|^\.python-version$"
)
for group in "${!groups[@]}"; do
  if [ "$files" = ALL ] || grep -qE "${groups[$group]}" <<<"$files"; then
    echo "$group=true"
  else
    echo "$group=false"
  fi
done
