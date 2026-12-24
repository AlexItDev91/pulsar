#!/bin/sh
# Local packaging smoke test. Never execute the generated installation command.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d "${TMPDIR:-/tmp}/pulsar-check.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
version=v0.0.0-dev.qa
host=$(go env GOOS)
arch=$(go env GOARCH)
case "$host-$arch" in
  darwin-arm64|darwin-amd64|linux-arm64|linux-amd64) ;;
  *) echo "Use a native macOS or Linux build host" >&2; exit 1 ;;
esac
sh packaging/build.sh "$version" "$work/out"
cd "$work/out"
shasum -a 256 -c SHA256SUMS
for target in arm64 amd64; do
  for os in linux darwin windows; do
    suffix=
    if [ "$os" = windows ]; then suffix=.exe; fi
    test -s "pulsar-$os-$target$suffix"
  done
  installer=pulsar-installer-linux-$target
  size=$(wc -c < "$installer" | tr -d ' ')
  digest=$(shasum -a 256 "$installer" | cut -d' ' -f1)
  grep -Fxq "$version linux $target $installer $size $digest" installers.txt
  grep -Fq "a=$target; pin=$size:$digest;" install-command.txt
done
test "$(wc -l < installers.txt)" -eq 2
test "$(wc -l < install-command.txt)" -eq 1
grep -Fq "https://github.com/AlexItDev91/pulsar/releases/download/$version/pulsar-installer-linux-" install-command.txt
sh -n install-command.txt
client=./pulsar-$host-$arch
"$client" install-command > "$work/actual"
cmp install-command.txt "$work/actual"
"$client" --demo --once > "$work/demo"
"$client" --stdin --once < "$work/demo" > "$work/copy"
cmp "$work/demo" "$work/copy"
if "$client" --stdin --once </dev/null >/dev/null 2>&1; then
  echo "Unexpected success with an empty stream" >&2
  exit 1
fi
echo "Local packaging checks passed for $host-$arch"
