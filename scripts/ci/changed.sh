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

# Workflow changes can affect every job. Tool version and installer changes
# stay in the straw group until the tools move out.
shared='^\.forgejo/workflows/'
declare -A groups=(
  [straw]="$shared|^(proto|bindings|sdks|server)/|^(go\.work|go\.work\.sum|pyproject\.toml|uv\.lock|\.python-version|\.tool-versions|Makefile|\.golangci\.yml)$|^scripts/"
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
