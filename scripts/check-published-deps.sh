#!/usr/bin/env bash
# Builds and tests each package against the versions it pins for its in-repo
# dependencies, the way a user who installs it from the registry gets it. The
# workspace (go.work, uv sources) hides a pin that is unreleased or too old.
# Usage: check-published-deps.sh [project...]   (default: sdks/go server sdks/python)
set -euo pipefail

root=$(git rev-parse --show-toplevel)
module_base=git.kwilabs.net/straw/straw-monorepo
pypi=https://git.kwilabs.net/api/packages/straw/pypi/simple
cd "$root"
fail=0

check_go() {
  local dir=$1 dep version
  while read -r dep version; do
    if ! git ls-remote --exit-code --tags origin "refs/tags/$dep/$version" >/dev/null; then
      echo "FAIL $dir requires $dep $version, which is not tagged. Release $dep/$version first." >&2
      return 1
    fi
  done < <(awk -v b="$module_base/" 'index($1, b) == 1 { sub(b, "", $1); print $1, $2 }' <(sed 's/^require //' "$dir/go.mod"))
  (cd "$dir" && export GOWORK=off GOFLAGS=-mod=mod GOPRIVATE=git.kwilabs.net && go build ./... && go test ./...)
}

check_python() {
  local dir=$1 work status=0
  work=$(mktemp -d)
  cp -r "$dir/tests" "$work/tests"
  uv build --quiet --no-sources --directory "$dir" --out-dir "$work/dist" &&
    (cd "$work" && uv run --quiet --isolated --no-project --index "$pypi" \
      --with "$(ls dist/*.whl)" python -m unittest discover -s tests) || status=$?
  rm -rf "$work"
  return "$status"
}

for project in "${@:-sdks/go server sdks/python}"; do
  for p in $project; do
    case "$p" in
      sdks/go | server) check_go "$p" ;;
      sdks/python) check_python "$p" ;;
      bindings/* | tools/*) true ;;
      *) echo "unknown project $p" >&2; false ;;
    esac && echo "ok   $p" || { echo "FAIL $p" >&2; fail=1; }
  done
done
exit "$fail"
