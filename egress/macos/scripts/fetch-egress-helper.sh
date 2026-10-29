#!/usr/bin/env bash
set -euo pipefail

readonly VERSION="0.3.0"
readonly BASE_URL="https://github.com/beremaran/straw-oss/releases/download/v${VERSION}"
readonly ARM64_SHA256="9f4546d132d4c78a5b7983c15276499fc0caaa6f3a0fa522f204e90b2943678c"
readonly AMD64_SHA256="7d9d0ba4ad21b06a0fb19c1cb6530707292e1fbe306115e271aacc303a8dac1c"

usage() {
    printf 'Usage: %s <arm64|x86_64|universal> <output>\n' "$0" >&2
    exit 2
}

[[ $# -eq 2 ]] || usage
readonly requested_arch="$1"
readonly output="$2"
readonly output_dir="$(dirname "$output")"
mkdir -p "$output_dir"

readonly temporary_dir="$(mktemp -d "${TMPDIR:-/tmp}/straw-egress-helper.XXXXXX")"
trap 'rm -rf "$temporary_dir"' EXIT

fetch_arch() {
    local arch="$1"
    local asset_arch expected destination actual
    case "$arch" in
        arm64)
            asset_arch="arm64"
            expected="$ARM64_SHA256"
            ;;
        x86_64)
            asset_arch="amd64"
            expected="$AMD64_SHA256"
            ;;
        *)
            usage
            ;;
    esac

    destination="$temporary_dir/straw-egress_${arch}"
    curl --fail --location --silent --show-error --proto '=https' --tlsv1.2 \
        "$BASE_URL/straw-egress_darwin_${asset_arch}" \
        --output "$destination"
    actual="$(shasum -a 256 "$destination" | cut -d ' ' -f 1)"
    if [[ "$actual" != "$expected" ]]; then
        printf 'Checksum mismatch for %s: expected %s, got %s\n' "$arch" "$expected" "$actual" >&2
        exit 1
    fi
    chmod 0755 "$destination"
}

case "$requested_arch" in
    arm64|x86_64)
        fetch_arch "$requested_arch"
        cp "$temporary_dir/straw-egress_${requested_arch}" "$output"
        ;;
    universal)
        fetch_arch arm64
        fetch_arch x86_64
        lipo -create \
            "$temporary_dir/straw-egress_arm64" \
            "$temporary_dir/straw-egress_x86_64" \
            -output "$output"
        lipo "$output" -verify_arch arm64 x86_64
        ;;
    *)
        usage
        ;;
esac

chmod 0755 "$output"
printf 'Prepared straw-egress v%s (%s) at %s\n' "$VERSION" "$requested_arch" "$output"
