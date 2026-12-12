#!/bin/sh
# go vet + the Go test suite (headless build tags) in the pinned toolchain.
# Runs as an unprivileged user (several tests rely on a write being refused)
# and outside the container marker (one test answers differently in a
# container).   scripts/test.sh [go test args...]   (default ./...)
set -eu
GO_IMAGE=golang:1.26.8-bookworm@sha256:dc9ad6c05acc7a88e5b71bde60a5fe3bd4b9f0db209011711b464107438a8107
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -a "$here/." "$work/src"
docker run --rm --network host ${GOPROXY:+-e GOPROXY="$GOPROXY"} -e GOTOOLCHAIN=local -e CGO_ENABLED=0 \
  -v "$work/src:/src" -w /src "$GO_IMAGE" sh -euc '
    rm -f /.dockerenv
    mkdir -p /tmp/home && chown -R 65532:65532 /src /tmp/home
    exec setpriv --reuid=65532 --regid=65532 --clear-groups env HOME=/tmp/home GOCACHE=/tmp/home/gocache GOMODCACHE=/tmp/home/gomod sh -euc "
      go vet -tags nogui ./...
      go test -tags nogui -count=1 \"\$@\"" sh "$@"' sh "${@:-./...}"
