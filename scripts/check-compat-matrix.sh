#!/usr/bin/env bash
# Check the supported-matrix claims in COMPATIBILITY.md that can be machine-verified.
#
# - sdks/go/go.mod pins exactly one version of bindings/go. The canonical line is the newest
#   released bindings/go tag. A pin lagging the canonical line is reported as a visible
#   finding (the bump rides the next Go SDK release), not a failure.
# - uv.lock's straw-protos (bindings/python) pin matches the released bindings tag (v0.4.0).
# - bindings/python/pyproject.toml version matches uv.lock's straw-protos pin.
#
# Exits non-zero when a structural claim is broken; the K4 pending-bump state is printed
# as a visible finding without failing the check.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

fail=0

# --- sdks/go/go.mod pin -------------------------------------------------------
go_mod=sdks/go/go.mod
pin_lines=$(grep -oE 'git\.kwilabs\.net/straw/straw-monorepo/bindings/go v[0-9]+\.[0-9]+\.[0-9]+' "$go_mod" | sort -u)

if [[ -z "$pin_lines" ]]; then
  echo "FAIL   sdks/go/go.mod: no bindings/go pin found" >&2
  fail=1
else
  pinned=$(echo "$pin_lines" | head -1 | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+')
  distinct=$(echo "$pin_lines" | wc -l | tr -d ' ')
  if [[ "$distinct" -gt 1 ]]; then
    echo "FAIL   sdks/go/go.mod: multiple bindings/go versions pinned: $(echo "$pin_lines" | tr '\n' ' ')" >&2
    fail=1
  fi
  canonical=$(git tag --list "bindings/go/v*" | sed 's#.*/v##' | sort -V | tail -1)
  if [[ -z "$canonical" ]]; then
    echo "NOTE   no bindings/go tags visible in this clone; canonical line not verified"
  elif [[ "$pinned" == "v$canonical" ]]; then
    echo "ok     sdks/go/go.mod pins bindings/go $pinned (matches canonical $canonical)"
  else
    echo "NOTE   sdks/go/go.mod pins bindings/go $pinned while the canonical release line is v$canonical"
    echo "       (the pin bump to v$canonical rides the next Go SDK release — pending, not fixed here)"
  fi
fi

# --- uv.lock straw-protos pin ---------------------------------------------------
uv_lock_version=$(grep -A1 -m1 'name = "straw-protos"' uv.lock | grep -oE 'version = "[^"]+"' | head -1 | sed 's/.*"\(.*\)"/\1/')
if [[ "$uv_lock_version" != "0.4.0" ]]; then
  echo "FAIL   uv.lock straw-protos version is '${uv_lock_version:-<missing>}', expected 0.4.0 (released bindings tag)" >&2
  fail=1
else
  echo "ok     uv.lock pins straw-protos (bindings/python) v$uv_lock_version"
fi

# --- bindings/python version vs uv.lock ------------------------------------------
project_version=$(grep -m1 -oE 'version = "[0-9]+\.[0-9]+\.[0-9]+"' bindings/python/pyproject.toml | sed 's/.*"\(.*\)"/\1/')
if [[ "$project_version" != "$uv_lock_version" ]]; then
  echo "FAIL   bindings/python/pyproject.toml version '${project_version:-<missing>}' != uv.lock straw-protos version '$uv_lock_version'" >&2
  fail=1
else
  echo "ok     bindings/python pyproject version ($project_version) matches uv.lock ($uv_lock_version)"
fi

if [[ "$fail" -ne 0 ]]; then
  echo "check-compat-matrix: supported-matrix claims broken (see above)" >&2
  exit 1
fi

echo "ok   check-compat-matrix: supported matrix checked (pin lag reported above, if any)"
