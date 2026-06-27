#!/bin/bash
set -e

VERSION="2.0.0a5"
OS=$(uname -s)
ARCH=$(uname -m)

if [ "$OS" = "Linux" ]; then
    # Detect libc type (gnu or musl)
    if ldd /bin/ls 2>&1 | grep -q musl; then
        LIBC="musl"
    else
        LIBC="gnu"
    fi
    SYSNAME="linux-$LIBC"
elif [ "$OS" = "Darwin" ]; then
    SYSNAME="macos"
else
    echo "Unsupported OS: $OS"
    exit 1
fi

# Normalize architecture names
if [ "$ARCH" = "x86_64" ]; then
    ARCH_NAME="x86_64"
elif [ "$ARCH" = "arm64" ] || [ "$ARCH" = "aarch64" ]; then
    ARCH_NAME="arm64"
    if [ "$OS" = "Linux" ]; then
        ARCH_NAME="aarch64"
    fi
else
    echo "Unsupported architecture: $ARCH"
    exit 1
fi

FILE="libcurl-impersonate-v${VERSION}.${ARCH_NAME}-${SYSNAME}.tar.gz"
URL="https://github.com/lexiforest/curl-impersonate/releases/download/v${VERSION}/${FILE}"

echo "Downloading libcurl-impersonate ${VERSION} for ${OS}/${ARCH}..."
mkdir -p deps
curl -L "$URL" -o "deps/${FILE}"

echo "Extracting to deps/..."
cd deps
tar -xzf "${FILE}"
rm "${FILE}"
cd ..

echo "libcurl-impersonate downloaded and extracted successfully to deps/"
