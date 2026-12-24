# First stable release readiness

**Status: unreleased.** This is the preparation record for 1.0.0. The current public download remains [v0.1.0-alpha.1](alpha.md). Local QA packages use an unrelated development identifier. Their download URLs do not point to a published build.

## Compatibility contract to review before 1.0.0

- Keep the client commands `pulsar [profile]`, `server add`, `server list`, `server autoload ID`, `install-command`, `--demo`, `--once`, `--stdin` and `--socket PATH`. Terminal artwork and column positions are presentation details.
- Protocol 1 consists of newline-delimited JSON snapshots bounded to 1 MiB including the newline. One stream has one node and generation with increasing sequence numbers. A jump signals missed frames. Existing metric names, states and units are stable. See [the measurement notes](local.md#reading-the-display). New fields must be optional. Breaking wire changes require a new protocol version and an explicit compatibility plan.
- Profile IDs select public settings on one workstation. The current reader accepts legacy `Environment` and ignores it. An old binary may reject new profiles. Preserve previous profiles before switching clients. Never copy a private SSH key into a profile.
- Maintain the server command interface and stable installation paths. A collector rollback and an SSH configuration change have different lifetimes. Upgrading the collector does not enroll a new device. Preserve the last working package, original node ID and opt-in flags. Never replace administrator edits silently.

## Local verification

From the repository root with Go, shasum and a native macOS or Linux shell, run `sh packaging/check.sh`. This builds temporary development artifacts, checks all six clients and both installer digests, compares the generated command to the native client output and round-trips a synthetic frame. It never runs the download command, contacts a target server, signs a file, tags Git or creates a release.

Run the following local checks from the same directory. The regular checks include gofmt, module verification, six vet targets, native tests, race detection and govulncheck. The Linux root check needs a local Alpine image and Docker for test isolation only. It runs installer, access and exporter tests, passing each compiled executable through stdin with no network or host volumes. The server installation itself has no Docker dependency.

```sh
sh packaging/verify.sh
sh packaging/verify.sh --linux-root
for os in linux darwin windows; do GOOS="$os" staticcheck ./... || exit 1; done
```

See the [itemized review results](audit.md) for test names and limitations.

The minimal Alpine image skips the login agent restart test when it lacks OpenSSH. Run it on a host with OpenSSH as well. Linux coverage percentages for parent test binaries exclude work in separate processes, including the chroot SSH launcher.

## Acceptance record

The pre-audit baseline was f5396ab. Testing used Go 1.27.5, macOS ARM64 and an isolated Debian 12 ARM64 VM with systemd, OpenSSH, local loopback and no external network. The VM used a local test launcher in place of network provisioning. No production service was restarted for these checks.

- **macOS ARM64.** Native demo and stdin round trip. A read-only SSH probe returned a version 1 snapshot with live process and memory data.
- **Debian ARM64.** Fresh local bundle installation without Docker, repeat installation with unchanged PID, rejection of changed node ID, previous and current clients reading the opposite collector via the local socket, and automatic rollback after an injected service start failure. Confirm readiness with a fresh snapshot after rollback. An active systemd state can precede socket availability.
- **SSH and restart.** Registered two disposable public keys twice each. Verified two entries, effective forced exporter, disabled forwarding and PTY, profile selection with spaces in the configuration path, and independent revocation. After cold boot the collector was enabled and active, the revoked key was refused and the other key still received a snapshot.
- **Scope.** The checks above used local test files. The full public download, native Windows, Intel macOS and Linux AMD64 installation path need separate acceptance. Cross-compilation alone does not demonstrate runtime support.

## Before publishing

1. On the new server, validate opt-in Docker monitoring including cgroup v2 read/write deltas and reconnects. Test Telegram against a private test channel, including setup, delivery outage, token rotation, restart, recovery and deduplication. Never use a production incident as a test.
2. Run native Windows checks with a regular account. Validate profile ACLs, SSH agent behavior across login, profile switching, resize, screen restoration and interruption. Repeat on the remaining target platforms and desktop key stores. Include agent expiry, sleep and changed host pins.
3. Repeat installation and rollback on a clean AMD64 VM. Verify identical behavior with and without sudo, a failed download, a mismatched digest and low free space. Retest against the exact revision selected for publication.
4. Record three paired workload trials and a 24-hour soak with zero, one and several viewers. Track CPU time, resident memory, disk writes, application latency, skipped frames and the effect of slow readers. See [resource budgets](monitoring.md).
5. Review the [unreleased changelog](../CHANGELOG.md). Only after explicit release approval, select the final commit, build and sign the distribution, verify the signatures and files independently and publish. Verify the public download from a clean client before recommending it for installation.

## Linux test environment

For coverage with OpenSSH, compile static Linux tests for the VM architecture with `CGO_ENABLED=0 GOOS=linux go test -c -cover -o "$out/" ./...` into a fresh directory. In a disposable Debian VM, as root, run each test executable by absolute path with `-test.v -test.gocoverdir=/tmp/cov` after creating the coverage directory. Some test children change directories before starting. Relative executable paths can fail. The SSH agent test uses a disposable home and agent. The launcher test uses a static stand-in inside a chroot. End-to-end viewer acceptance uses real OpenSSH separately.
