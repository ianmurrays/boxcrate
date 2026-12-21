#!/bin/sh
# Builds a release into dist/: both binaries, checksums.txt and checksums.txt.sig, then checks the
# signature against the keys built into boxcrate. Usage: RELEASE_SIGNING_KEY=<PEM> scripts/build-release.sh vX.Y.Z
set -eu
tag=$1
: "${RELEASE_SIGNING_KEY:?RELEASE_SIGNING_KEY must hold the ed25519 private key as PEM}"
rm -rf dist && mkdir dist
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X github.com/ianmurrays/boxcrate/internal/release.Version=$tag" \
    -o "dist/boxcrate-linux-$arch" ./cmd/boxcrate
done
(cd dist && sha256sum boxcrate-linux-* > checksums.txt)
key=$(mktemp) && trap 'rm -f "$key"' EXIT
printf '%s\n' "$RELEASE_SIGNING_KEY" > "$key"
# The signature covers the tag too (see release.Signed), so old files can't pose as a new release.
msg=$(mktemp) && trap 'rm -f "$key" "$msg"' EXIT
{ printf '%s\n' "$tag"; cat dist/checksums.txt; } > "$msg"
openssl pkeyutl -sign -rawin -inkey "$key" -in "$msg" -out dist/checksums.txt.sig
# A signature boxcrate cannot verify would strand every Host on this release.
BOXCRATE_DIST="$PWD/dist" BOXCRATE_TAG="$tag" go test -count=1 -run TestReleaseSignature ./internal/release
# A wrong -X path is silently ignored, and a release that says "dev" never offers upgrades.
test "$(./dist/boxcrate-linux-amd64 version)" = "$tag"
