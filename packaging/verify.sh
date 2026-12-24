#!/bin/sh
# Local verification. Use --linux-root separately for the installer and SSH chroot tests.
set -eu
cd "$(dirname "$0")/.."

if [ "$#" -eq 1 ] && [ "$1" = --linux-root ]; then
  work=$(mktemp -d "${TMPDIR:-/tmp}/pulsar-tests.XXXXXXXX")
  trap 'rm -rf "$work"' EXIT
  for pkg in cmd/installer internal/access cmd/exporter; do
    echo "Testing $pkg under Linux root"
    GOOS=linux CGO_ENABLED=0 go test -c -cover -o "$work/check" "./$pkg"
    # Only the test executable enters the container. No host mounts or network.
    docker run --rm --pull=never --network none --user 0:0 -i alpine:latest sh -ec '
      cat >/tmp/check
      chmod 700 /tmp/check
      mkdir /tmp/coverage
      exec /tmp/check -test.v -test.gocoverdir=/tmp/coverage -test.coverprofile=/tmp/cover.out
    ' < "$work/check"
  done
  exit 0
fi
if [ "$#" -ne 0 ]; then
  echo "Usage: sh packaging/verify.sh [--linux-root]" >&2
  exit 2
fi

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  printf 'Run gofmt on these files:\n%s\n' "$unformatted" >&2
  exit 1
fi
go mod verify
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    GOOS=$os GOARCH=$arch CGO_ENABLED=0 go vet ./...
  done
done
go test ./...
go test -race ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
