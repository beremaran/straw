#!/usr/bin/env bash
# Check that release-convention tags have a matching `## v<version>` heading in
# the corresponding CHANGELOG.md. release.yml triggers on tags matching
# `<project-path>/v<version>` for the five release projects: server,
# bindings/go, bindings/python, sdks/go and sdks/python.
#
# Policy (documented, nothing fabricated):
# - Projects with a CHANGELOG.md are checked: every tag needs a heading in
#   `<project>/CHANGELOG.md` that mentions the version (a strict `## v<version>`,
#   or, for date-suffixed `## <version> - <date>` headings such as server, a
#   heading mentioning the bare version).
# - Projects listed here without a CHANGELOG.md (currently bindings/go and
#   bindings/python) are reported as skipped, since the release convention
#   does not require them to keep one.
# - Missing headings fail loudly. Exits 0 only when changelog headings match
#   all tags.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

projects=(server bindings/go bindings/python sdks/go sdks/python)

fail=0

for project in "${projects[@]}"; do
  changelog="$project/CHANGELOG.md"
  if [[ ! -f "$changelog" ]]; then
    echo "skip   $project: no CHANGELOG.md (release convention does not require one)"
    continue
  fi
  while read -r tag; do
    version="${tag#*/v}"
    if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]]; then
      echo "FAIL   $project: tag '$tag' is not a v<version> tag" >&2
      fail=1
      continue
    fi
    if ! grep -qE "^## .*v?$version" "$changelog"; then
      echo "FAIL   $project: missing heading mentioning v$version for tag $tag" >&2
      fail=1
    fi
  done < <(git tag --list "$project/*" | sort)
done

if [[ "$fail" -ne 0 ]]; then
  echo "check-changelog-tags: changelog headings do not match tags (see above)" >&2
  exit 1
fi

echo "ok   check-changelog-tags: changelog headings match tags"
