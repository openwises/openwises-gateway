#!/bin/sh
# Reproducible headless build of openwises-gateway for linux/amd64 and
# linux/arm64 in a pinned Go toolchain image. Same source + same pins =
# byte-identical binaries (CGO off, -trimpath, no build id, no VCS stamp).
#   scripts/build.sh [outdir]          (VERSION=... overrides the version)
set -eu
GO_IMAGE=golang:1.26.8-bookworm@sha256:dc9ad6c05acc7a88e5b71bde60a5fe3bd4b9f0db209011711b464107438a8107
VERSION=${VERSION:-0.1.1277}
here=$(cd "$(dirname "$0")/.." && pwd)
out=$(mkdir -p "${1:-$here/dist}" && cd "${1:-$here/dist}" && pwd)
docker run --rm --network host ${GOPROXY:+-e GOPROXY="$GOPROXY"} -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod \
  -e GOTOOLCHAIN=local -e GOFLAGS=-mod=readonly -e CGO_ENABLED=0 -e SOURCE_DATE_EPOCH=0 \
  -v "$here:/src:ro" -v "$out:/out" -w /src "$GO_IMAGE" sh -euc '
    go version
    for arch in amd64 arm64; do
      GOOS=linux GOARCH=$arch go build -tags nogui -trimpath -buildvcs=false \
        -ldflags "-s -w -buildid= -X main.version='"$VERSION"'" \
        -o /out/openwises-gateway-linux-$arch .
    done'
cp "$here/LICENSES/THIRD-PARTY-NOTICE.txt" "$out/"
(cd "$out" && sha256sum openwises-gateway-linux-* > SHA256SUMS && cat SHA256SUMS)
