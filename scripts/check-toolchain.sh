#!/usr/bin/env bash
# Fails when a toolchain version drifts from .tool-versions: the workspace Go
# version, any module's minimum Go above it, the harvester Node image, or a
# workflow that hardcodes a version instead of reading the file. Also fails
# when a workflow uses an action by tag instead of by commit SHA.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"
version() { awk -v t="$1" '$1 == t { print $2 }' .tool-versions; }
go_version=$(version golang)
node_version=$(version nodejs)
fail=0
problem() { echo "$1" >&2; fail=1; }

work_go=$(awk '$1 == "go" { print $2; exit }' go.work)
[ "$work_go" = "$go_version" ] || problem "go.work says go $work_go, .tool-versions says $go_version"

while read -r mod; do
  min=$(awk '$1 == "go" { print $2; exit }' "$mod")
  [ "$(printf '%s\n%s\n' "$min" "$go_version" | sort -V | tail -1)" = "$go_version" ] ||
    problem "$mod needs go $min, newer than the pinned $go_version"
done < <(git ls-files '*go.mod')

grep -q "^FROM .*node:$node_version-" tools/harvester/Dockerfile ||
  problem "tools/harvester/Dockerfile does not use node:$node_version"

if grep -nE '^\s*(go|node|python)-version:|^\s*version: v?[0-9]' .forgejo/workflows/*.yml | grep -vE 'python-version: (\[|\$\{\{ matrix)'; then
  problem "workflows must read tool versions from .tool-versions or .python-version"
fi

if grep -nE '^\s*-?\s*uses:' .forgejo/workflows/*.yml | grep -vE '@[0-9a-f]{40}( |$)'; then
  problem "workflows must pin actions to a full commit SHA"
fi

exit "$fail"
