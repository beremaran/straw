#!/usr/bin/env bash
set -euo pipefail

readonly VERSION="v0.3.0"
readonly ROOT="$(cd "$(dirname "$0")/.." && pwd)"
readonly OUTPUT="$ROOT/Vendor/Helpers"
readonly SOURCE="$ROOT/Vendor/straw-oss"
readonly WORK="$(mktemp -d "${TMPDIR:-/tmp}/straw-egress-ios-helper.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT

usage() {
    printf 'Usage: %s\n' "$0" >&2
    printf 'Builds the pinned straw-egress helper for iPad devices and the simulator.\n' >&2
    exit 2
}

[[ $# -eq 0 ]] || usage

command -v go >/dev/null 2>&1 || {
    printf 'Go is required to build the helper.\n' >&2
    exit 1
}
xcrun --sdk iphoneos --show-sdk-path >/dev/null 2>&1 || {
    printf 'The iOS SDK is required to build the helper.\n' >&2
    exit 1
}

printf 'Preparing straw-oss %s source\n' "$VERSION"
if [[ ! -d "$SOURCE/.git" ]]; then
    git clone --quiet https://github.com/beremaran/straw-oss.git "$SOURCE"
fi
git -C "$SOURCE" fetch --quiet --tags origin
git -C "$SOURCE" checkout --quiet --detach "$VERSION"

mkdir -p "$OUTPUT"

printf 'Building device helper (ios/arm64)\n'
SDKROOT_DEV="$(xcrun --sdk iphoneos --show-sdk-path)"
(
    cd "$SOURCE"
    CGO_ENABLED=1 GOOS=ios GOARCH=arm64 \
        CC="$(xcrun --sdk iphoneos -f clang) -arch arm64 -miphoneos-version-min=17.0 -isysroot $SDKROOT_DEV" \
        go build -trimpath -buildvcs=false -ldflags='-s -w' \
        -o "$OUTPUT/straw-egress-device" ./cmd/egress
)

printf 'Building simulator helper (darwin/arm64)\n'
(
    cd "$SOURCE"
    CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
        go build -trimpath -buildvcs=false -ldflags='-s -w' \
        -o "$OUTPUT/straw-egress-simulator" ./cmd/egress
)

chmod 0755 "$OUTPUT/straw-egress-device" "$OUTPUT/straw-egress-simulator"

# Ad-hoc signing keeps the helpers executable on Apple Silicon (and inside the
# simulator, which shares the host kernel). Release builds should replace '-'
# with the team's development certificate.
codesign --force --sign - "$OUTPUT/straw-egress-device"
codesign --force --sign - "$OUTPUT/straw-egress-simulator"

file "$OUTPUT/straw-egress-device" "$OUTPUT/straw-egress-simulator"
printf 'Prepared straw-egress %s helpers in %s\n' "$VERSION" "$OUTPUT"
