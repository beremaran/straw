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
# (.tool-versions, scripts/) can change the Python toolchain, so they run the
# python group too. Harvester and Playwright are tested in their own repositories.
shared='^\.forgejo/workflows/'
declare -A groups=(
  [straw]="$shared|^(proto|bindings|sdks|server)/|^(go\.work|go\.work\.sum|pyproject\.toml|uv\.lock|\.python-version|\.tool-versions|Makefile|\.golangci\.yml)$|^scripts/"
  [python]="$shared|^(proto|bindings/python|sdks/python)/|^(pyproject\.toml|uv\.lock|\.python-version|\.tool-versions)$|^scripts/"
)
for group in "${!groups[@]}"; do
  if [ "$files" = ALL ] || grep -qE "${groups[$group]}" <<<"$files"; then
    echo "$group=true"
  else
    echo "$group=false"
  fi
done
