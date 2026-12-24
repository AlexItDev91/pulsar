#!/bin/sh
# Run from the repository root with Go and shasum installed.
set -eu
version=${1:?release tag required}
out=${2:?new output directory required}
printf '%s\n' "$version" | grep -Eq '^v[0-9][0-9.a-z-]{1,61}$'
case "$version" in *[!0-9a-z.-]*) exit 1;; esac
mkdir "$out"
stage=$(mktemp -d ./.bundle.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/payload"
cp cmd/installer/*.go "$stage/"
export CGO_ENABLED=0
build() {
  go build -buildvcs=false -trimpath -ldflags "-s -w $flags" -o "$1" "$2"
}
flags=
pins="-X main.releaseVersion=$version"
for arch in arm64 amd64; do
  export GOOS=linux GOARCH=$arch
  flags=
  for part in collector exporter; do
    build "$stage/payload/$part" "./cmd/$part"
  done
  flags="-X main.version=$version"
  file="$out/pulsar-installer-linux-$arch"
  build "$file" "$stage"
  size=$(wc -c < "$file" | tr -d ' ')
  digest=$(shasum -a 256 "$file" | cut -d' ' -f1)
  pins="$pins -X main.${arch}Pin=$size:$digest"
  echo "$version linux $arch ${file##*/} $size $digest" >> "$out/installers.txt"
done
flags=$pins
for arch in arm64 amd64; do
  for os in darwin linux windows; do
    export GOOS=$os GOARCH=$arch
    suffix=
    if [ "$os" = windows ]; then suffix=.exe; fi
    build "$out/pulsar-$os-$arch$suffix" ./cmd/pulsar
  done
done
unset GOOS GOARCH
build "$stage/local" ./cmd/pulsar
"$stage/local" install-command > "$out/install-command.txt"
(cd "$out" && shasum -a 256 pulsar-* *.txt > SHA256SUMS)
