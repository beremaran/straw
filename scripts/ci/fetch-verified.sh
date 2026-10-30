#!/usr/bin/env bash
# Downloads <url> to <dir>/<name> and fails unless it matches the checksum
# pinned for <name> in checksums.txt.
# Usage: fetch-verified.sh <url> <name> <dir>
set -euo pipefail

url=$1 name=$2 dir=$3
sums=$(dirname "${BASH_SOURCE[0]}")/checksums.txt
line=$(awk -v n="$name" '$2 == n' "$sums")
[ -n "$line" ] || { echo "no checksum pinned for $name in $sums" >&2; exit 1; }
curl -fsSL -o "$dir/$name" "$url"
(cd "$dir" && sha256sum --check --quiet --strict <<<"$line")
