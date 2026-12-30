#!/usr/bin/env bash
# Build dist/linux-amd64-casaos-cli-<version>.tar.gz (same layout as the upstream release asset).
#
# Local:  docker run --rm --platform linux/amd64 -v "$PWD":/src -w /src \
#           -e COMMIT=$(git rev-parse --short HEAD) -e SOURCE_DATE_EPOCH=$(git log -1 --format=%ct) \
#           golang:1 release/build.sh
# CI:     see .github/workflows/release-craig.yml
#
# Generated OpenAPI clients (codegen/, gitignored) are produced here by `go generate` from the
# specs pinned in specs/ (taken from the service tags we run), not from upstream `main`.
# `go generate` runs oapi-codegen via the Go module proxy, so it needs network access.
set -euo pipefail
cd "$(dirname "$0")/.."

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
export GOFLAGS="${GOFLAGS:--buildvcs=false}"
export CGO_ENABLED=0 # the CLI has no cgo deps; this gives a truly static binary

VERSION="$(tr -d '[:space:]' < release/VERSION)"       # e.g. v0.4.19
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo unknown)}"
EPOCH="${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct 2>/dev/null || date +%s)}"
DATE="$(date -u -d "@${EPOCH}" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -r "${EPOCH}" +%Y-%m-%dT%H:%M:%SZ)"

go generate ./...
go vet ./...
go test ./...

OUT="dist"
STAGE="${OUT}/stage"
ASSET="linux-amd64-casaos-cli-${VERSION}.tar.gz"
[ ! -d "${OUT}" ] || rm -rf "${OUT}" # (guarded: avoids a docker-on-macOS stale dir entry error)
mkdir -p "${STAGE}"
cp -R build "${STAGE}/build"

# same flags as upstream's goreleaser config (amd64 only, no upx)
GOOS=linux GOARCH=amd64 go build -trimpath \
  -tags 'musl netgo osusergo' \
  -ldflags "-s -w -extldflags '-static' -X main.version=${VERSION#v} -X main.commit=${COMMIT} -X main.date=${DATE}" \
  -o "${STAGE}/build/sysroot/usr/bin/casaos-cli" .

# no directory entries, sorted, fixed owner/mtime, like the upstream asset
(cd "${STAGE}" && find build -type f | LC_ALL=C sort > ../files.txt)
tar -C "${STAGE}" -czf "${OUT}/${ASSET}" \
  --owner=0 --group=0 --numeric-owner --mtime="@${EPOCH}" -T "${OUT}/files.txt"
rm -rf "${STAGE}" "${OUT}/files.txt"
(cd "${OUT}" && sha256sum "${ASSET}" > "${ASSET}.sha256")
echo "built ${OUT}/${ASSET}"
