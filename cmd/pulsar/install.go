package main

import (
	"errors"
	"fmt"
	"regexp"
)

var releaseVersion, amd64Pin, arm64Pin string

func installCommand() (string, error) {
	pin := regexp.MustCompile("^[1-9][0-9]{0,8}:[a-f0-9]{64}$")
	if !regexp.MustCompile("^v[0-9][0-9.a-z-]{1,61}$").MatchString(releaseVersion) || !pin.MatchString(amd64Pin) || !pin.MatchString(arm64Pin) {
		return "", errors.New("use a packaged client with pinned installer checksums")
	}
	return fmt.Sprintf(`sudo sh -ec 'test "$(uname -s)" = Linux; case "$(uname -m)" in x86_64) a=amd64; pin=%s;; aarch64|arm64) a=arm64; pin=%s;; *) echo "Unsupported CPU" >&2; exit 1;; esac; umask 077; d=$(mktemp -d /var/tmp/pulsar.XXXXXXXX); trap "rm -f $d/i; rmdir $d" EXIT; curl -q -fsSL --proto =https --proto-redir =https --max-time 180 --max-filesize "${pin%%%%:*}" -o "$d/i" "https://github.com/AlexItDev91/pulsar/releases/download/%s/pulsar-installer-linux-$a"; test "$(wc -c < "$d/i")" -eq "${pin%%%%:*}"; echo "${pin#*:}  $d/i" | sha256sum -c -; chmod 700 "$d/i"; "$d/i" install'`, amd64Pin, arm64Pin, releaseVersion), nil
}
