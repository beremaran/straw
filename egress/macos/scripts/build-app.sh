#!/usr/bin/env bash
set -euo pipefail

readonly root="$(cd "$(dirname "$0")/.." && pwd)"
readonly app_name="Straw Egress"
readonly app="$root/dist/${app_name}.app"
readonly helper="$root/.build/helper/straw-egress"

"$root/scripts/fetch-egress-helper.sh" universal "$helper"

swift build \
    --package-path "$root" \
    --configuration release \
    --arch arm64 \
    --arch x86_64

readonly binary_directory="$(swift build \
    --package-path "$root" \
    --configuration release \
    --arch arm64 \
    --arch x86_64 \
    --show-bin-path)"

rm -rf "$app"
mkdir -p \
    "$app/Contents/MacOS" \
    "$app/Contents/Helpers" \
    "$app/Contents/Resources"

cp "$root/Resources/Info.plist" "$app/Contents/Info.plist"
cp "$binary_directory/StrawEgressDesktop" "$app/Contents/MacOS/$app_name"
cp "$binary_directory/StrawEgressWatchdog" "$app/Contents/Helpers/worker-watchdog"
cp "$helper" "$app/Contents/Helpers/straw-egress"
cp "$root/LICENSE" "$app/Contents/Resources/LICENSE.txt"
cp "$root/THIRD_PARTY_NOTICES.md" "$app/Contents/Resources/THIRD_PARTY_NOTICES.md"
chmod 0755 \
    "$app/Contents/MacOS/$app_name" \
    "$app/Contents/Helpers/worker-watchdog" \
    "$app/Contents/Helpers/straw-egress"

# Ad-hoc signing keeps the local bundle internally consistent. Distribution
# builds should replace '-' with a Developer ID and then be notarized.
codesign --force --sign - --timestamp=none "$app/Contents/Helpers/straw-egress"
codesign --force --sign - --timestamp=none "$app/Contents/Helpers/worker-watchdog"
codesign --force --deep --sign - --timestamp=none "$app"
codesign --verify --deep --strict "$app"

printf 'Built %s\n' "$app"
