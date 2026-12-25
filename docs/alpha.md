# Test a Pulsar prerelease

Use a disposable Linux VM with systemd, OpenSSH, local users, a standard SSH configuration and an independent provider console. Keep an administrative session open. Start with **host metrics only**. The alpha.1 release has no external alerts, automatic recovery, reconnect loop, screen-lock integration or unattended SSH enrollment. See [access](access.md) for current source builds. Keep clocks synchronized.

## Verify the download

Download the [tagged release](https://github.com/AlexItDev91/pulsar/releases/tag/v0.1.0-alpha.1). Get `allowed_signers`, `SHA256SUMS`, `SHA256SUMS.sig` and your client. Use an independently confirmed release fingerprint. A key from the download alone cannot establish trust. Check that the signer file contains just one line for `pulsar`. For example, on an Apple Silicon Mac run these commands from the download directory.

```sh
cat allowed_signers
cut -d' ' -f2- allowed_signers | ssh-keygen -lf -
ssh-keygen -Y verify -f allowed_signers -I pulsar -n file -s SHA256SUMS.sig < SHA256SUMS
grep '  pulsar-darwin-arm64$' SHA256SUMS | shasum -a 256 -c -
```

Stop on any mismatch. Substitute your exact filename on other platforms. Put the verified binary in a trusted directory on your PATH as `pulsar` or `pulsar.exe` and grant execute permission on Unix. The binaries have no Apple notarization or Windows code signing.

## Install on the VM

Run **`pulsar install-command` on your workstation**. Paste its single line into the VM console. Without a client, verify `install-command.txt` against the signed checksums first. A root console can omit the initial `sudo`. Requires curl, CA certificates, sha256sum, executable /var/tmp, systemctl, getent and standard user administration tools. The command pins both Linux builds by size and SHA-256. It makes no SSH changes.

The node ID defaults to the hostname. To override it, add `--name lab-node` immediately after the final `install` inside the quotes. On a dedicated Docker test host, add `--docker` there **only** if you accept root-equivalent Docker socket access for the collector. The viewer stays outside the docker group. Repeat the same options on subsequent installs.

Check `systemctl status pulsar-collector` and `journalctl -u pulsar-collector`. The unit starts on boot and restarts three seconds after a failure. The collector uses a group-accessible Unix socket. There is no Pulsar TCP listener.

## Enroll one device

1. On the workstation, load a dedicated passphrase-protected Ed25519 viewing key into the system ssh-agent. Run `pulsar server add`, select its fingerprint and copy the displayed **public** key. Keep private keys in the operating system's SSH tooling.
2. On the trusted VM console run `sudo /opt/pulsar/current/installer authorize`. Verify the viewer fingerprint before typing `AUTHORIZE`. On first use the installer backs up sshd_config under /etc/pulsar, adds a final Match User block, validates the configuration and reloads the SSH service. Verify a separate administrative login before closing the console.
3. In the workstation wizard enter a short lowercase profile ID, environment label (alpha.1 only), host, port, collector node ID and the server's full Ed25519 public key from that console. Check the host fingerprint independently and type the profile ID. Pulsar saves the public profile only after receiving a fresh matching snapshot. A profile stores no passwords or private keys.
4. Run `pulsar server list`, `pulsar --once lab` or `pulsar lab` with your profile ID. Without arguments, Pulsar offers enrollment, connects to a single profile or displays a numbered menu. Press **s** to switch between profiles. Run the client again after a disconnect.

Profiles are individual JSON files in ~/Library/Application Support/Pulsar on macOS, the XDG configuration directory under pulsar on Linux and LocalAppData under Pulsar on Windows. The client ignores personal SSH configuration. It uses the selected agent key and a temporary known_hosts file built from the pinned public key.

## Operational limits

Use an unmodified SSH baseline. A loopback effective-configuration check cannot certify every site-specific Match rule, external key source or access control policy. If enrollment stops after creating an account, inspect the account, active SSH policy and /etc/pulsar/sshd_config.before-pulsar from the independent console before retrying. Resolve conflicting changes manually. Never blindly replace a newer SSH configuration with the backup. To revoke access, remove the corresponding public entry from /etc/pulsar/authorized_keys as administrator and close that viewer's active sessions.

To stop collection use `sudo systemctl disable --now pulsar-collector`. This preserves files and SSH configuration. For this test use a disposable VM. Automated removal, Ansible, upgrades across different unit definitions and acceptance across distributions remain pending.

## Build locally

From a clean source checkout run `sh packaging/build.sh v0.1.0-alpha.1 /path/to/new-output-directory` with Go and shasum. This builds unsigned artifacts and checksums. Sign SHA256SUMS separately with a dedicated release identity before distribution.
