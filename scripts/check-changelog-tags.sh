#!/usr/bin/env bash
# Check that release-convention tags have a matching version heading in the
# consolidated root CHANGELOG.md. release.yml triggers on tags matching
# `<project-path>/v<version>` for the five release projects: server,
# bindings/go, bindings/python, sdks/go and sdks/python.
#
# Policy (documented, nothing fabricated):
# - The root CHANGELOG.md owns all release history, one section per project:
#   Server, Protocol and bindings (shared by bindings/go and bindings/python),
#   Go SDK, and Python SDK.
# - Every tag needs a heading inside its project's section: a strict
#   `### v<version>` (optionally date- or note-suffixed) for server and the
#   SDKs, and `### <project>/v<version>` for the bindings, whose releases keep
#   their tag-path names because they share one section.
# - Missing headings fail loudly. Exits 0 only when changelog headings match
#   all tags.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

changelog="CHANGELOG.md"
if [[ ! -f "$changelog" ]]; then
  echo "FAIL   no root CHANGELOG.md" >&2
  exit 1
fi

section_for() {
  case "$1" in
    server) echo "Server" ;;
    bindings/go | bindings/python) echo "Protocol and bindings" ;;
    sdks/go) echo "Go SDK" ;;
    sdks/python) echo "Python SDK" ;;
    *) echo "" ;;
  esac
}

fail=0

while read -r tag; do
  project="${tag%/v*}"
  version="${tag#*/v}"
  if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]]; then
    echo "FAIL   tag '$tag' is not a v<version> tag" >&2
    fail=1
    continue
  fi
  section=$(section_for "$project")
  if [[ -z "$section" ]]; then
    echo "FAIL   tag '$tag': no CHANGELOG section maps to project '$project'" >&2
    fail=1
    continue
  fi
  # Section body: from "## <section>" up to the next level-2 heading.
  body=$(awk -v sec="## $section" '
    $0 == sec { inside = 1; next }
    inside && /^## / { inside = 0 }
    inside { print }
  ' "$changelog")
  if [[ -z "$body" ]]; then
    echo "FAIL   missing section '## $section' in $changelog" >&2
    fail=1
    continue
  fi
  # Anchored so "Unreleased (proposed v0.3.0)" never satisfies a v0.3.0 tag.
  version_re="${version//./\\.}"
  if [[ "$project" == bindings/* ]]; then
    heading_re="^### ${project}/v${version_re}( |\$)"
  else
    heading_re="^### v${version_re}( |\$)"
  fi
  if ! grep -qE "$heading_re" <<<"$body"; then
    echo "FAIL   missing heading for tag $tag in section '## $section' of $changelog" >&2
    fail=1
  fi
done < <(git tag --list 'server/*' 'bindings/go/*' 'bindings/python/*' 'sdks/go/*' 'sdks/python/*' | sort)

if [[ "$fail" -ne 0 ]]; then
  echo "check-changelog-tags: changelog headings do not match tags (see above)" >&2
  exit 1
fi

echo "ok   check-changelog-tags: changelog headings match tags"
