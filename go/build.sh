#!/bin/sh
# Build binary statis (tanpa dependensi) untuk Linux ARM.
#   ./build.sh            -> dist/blog-api-linux-arm64, dist/blog-api-linux-armv7
#   ./build.sh amd64      -> tambahan dist/blog-api-linux-amd64
set -e
cd "$(dirname "$0")"
mkdir -p dist
VERSI=$(git describe --tags --always 2>/dev/null || echo dev)

build() { # GOARCH [GOARM] nama
  echo "build $3"
  CGO_ENABLED=0 GOOS=linux GOARCH=$1 GOARM=$2 \
    go build -trimpath -ldflags "-s -w" -o "dist/$3" .
}

build arm64 "" blog-api-linux-arm64
build arm 7 blog-api-linux-armv7
[ "$1" = "amd64" ] && build amd64 "" blog-api-linux-amd64

cd dist && (sha256sum blog-api-linux-* 2>/dev/null || shasum -a 256 blog-api-linux-*) > SHA256SUMS
echo "selesai ($VERSI):" && ls -l
