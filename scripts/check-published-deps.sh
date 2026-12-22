#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
module_base=github.com/beremaran/straw
pypi=https://pypi.org/simple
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
  (cd "$dir" && export GOWORK=off GOFLAGS=-mod=mod GOPRIVATE=github.com/beremaran/straw && go build ./... && go test ./...)
}

check_python() {
  local dir=$1 work status=0
  work=$(mktemp -d)
  cp -R "$dir/tests" "$work/tests"
  uv build --quiet --no-sources --directory "$dir" --out-dir "$work/dist" &&
    (cd "$work" && uv run --quiet --isolated --no-project --python "$(cat "$root/.python-version")" --index "$pypi" \
      --with "$(ls dist/*.whl)" python -m unittest discover -s tests) || status=$?
  rm -rf "$work"
  return "$status"
}

for project in "${@:-sdks/go sdks/python}"; do
  for p in $project; do
    status=0
    case "$p" in
      sdks/go) check_go "$p" || status=$? ;;
      sdks/python) check_python "$p" || status=$? ;;
      bindings/* | tools/*) ;;
      *) echo "unknown project $p" >&2; status=1 ;;
    esac
    if (( status == 0 )); then
      echo "ok   $p"
    else
      echo "FAIL $p" >&2
      fail=1
    fi
  done
done
exit "$fail"
