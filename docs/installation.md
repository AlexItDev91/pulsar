# Installing the Pulsar client and agent

For current commands, supported features and limitations, see the [alpha guide](alpha.md). See [release readiness](readiness.md) for the tested scope of source builds. The following sections describe the target design and acceptance criteria. Keep real profiles and keys out of the repository.

## One repository, separate packages

One Go module provides several entry points and a shared release version. Install only the client on a workstation. The Linux server bundle contains separate programs with distinct privileges.

| Path | Purpose | Installation target |
|---|---|---|
| `cmd/pulsar` | Terminal interface, profiles, and system OpenSSH launcher | macOS, Windows, Linux |
| `cmd/installer` | Self-contained server installer with environment checks and rollback | Linux, invoked from the console or Ansible |
| `cmd/collector` | Collect full snapshots on demand | Linux, persistent systemd service |
| `cmd/exporter` | Read the local summary and stream it over SSH | Linux, runs only during a viewing session |
| `cmd/installer alerts` | [Optional host checks and Telegram delivery](health.md) | Linux, dedicated systemd service |
| `internal/protocol` | Snapshot and event formats, units, version, and compatibility checks | Compiled into the programs that need it |
| `packaging` and `docs` | Service templates and instructions for setup, upgrades, compatibility, and removal | Release bundle and documentation |

Keep server control modules out of the client. Linux dependencies must allow client builds for other platforms. Test both old and new clients against shared stream fixtures. Version the protocol independently of the release.

When using Ansible, store fleet settings separately from Pulsar’s source code. Applications on the monitored host must run independently of the agent.

## One-command installation on the server

Support Linux systems running systemd on amd64 and arm64. An administrator pastes one release-specific command into a new server’s console. The host needs no Ansible, source checkout, Git, Go, or prior Pulsar installation. The first release assumes standard system utilities, curl, a trusted certificate store, sha256sum, and administrative privileges. List supported distributions only after testing.

### Getting the command

- Build self-contained executable installers for both architectures with the appropriate programs and service templates embedded. Include the release version, platform, file name, size, and SHA-256 digest of each installer in the signed manifest.
- Provide an **Install on a new server** client action and a `pulsar install-command` command. Both produce one copyable line from a verified manifest. Include the same line in trusted release instructions for administrators without a client. Pulsar never asks for an administrative SSH key or runs the command remotely.
- Pin the HTTPS URLs and expected digests of both builds in the command. Establish trust through a previously verified manifest signature or independently verified instructions. A program and checksum from the same unverified location cannot establish provenance. Never pipe a downloaded response directly into an interpreter.
- For public releases, link to a specific [GitHub release asset](https://docs.github.com/en/rest/releases/assets#get-a-release-asset). For a private mirror, arrange access through a trusted network first. Keep tokens, passwords, and temporary signed URLs out of commands and shell history. Open no new port on the target server.
- For an isolated network, transfer the verified installer in advance and check it against the trusted manifest. A proposed command after transfer is `sudo ./pulsar-installer install`. A clean offline host needs a local copy of the installer.

### What the command does

1. Detect Linux and the CPU architecture. Check required tools and stop on an unknown platform. Download the matching file to a private temporary directory. Verify the HTTPS response, file size, and SHA-256 digest before execution. On failure, remove only temporary files created by this run. Prevent file replacement between verification and privileged execution.
2. Run the verified installer with administrative privileges. A standard sudo prompt is acceptable. Acquire an installation lock and check systemd, available space, existing versions, permissions, and user or file conflicts. Preserve unrelated settings. If Docker is absent, install host monitoring alone and leave Docker uninstalled.
3. Install the bundle and enable collector startup as described below. Local installation can succeed before configuring an external monitor or registering a viewing key. Report external alerts and viewing access as separate states. A local installation alone does not establish production readiness.
4. Offer to register a public viewing key after fingerprint confirmation or defer enrollment. Leave SSH untouched if enrollment is skipped. Follow the [first connection procedure](access.md#first-connection). If SSH validation fails, restore previous settings and preserve administrative access. Display the version, host ID, service status, host fingerprint, and host public key for independent verification.
5. On repeat runs with the same version and options, preserve configuration, authorized access, and history. Leave unchanged running services alone. To upgrade, use the command for the selected release. Check health and restore the previous bundle on failure.

## Release and Ansible deployment

1. Build client archives for each OS and architecture and a server installer for the target Linux architecture from a reviewed revision outside the production VM. Include a file list, checksums, signature, and compatibility notes. GitHub Releases is the proposed distribution channel. Keep an independent copy of the verified bundle for disaster recovery.
2. Fetch a specific release on the control machine. Verify its signature with a standard tool and a previously trusted release key obtained separately from the installer. Check digests and target architecture. Stop before changing the host if verification fails. Never select `latest` automatically.
3. Run the Ansible role from the control machine using separate administrative access. Verify the host key through the provider console before the first administrative connection. Transfer the verified installer over SSH, recheck integrity on the target, and invoke the same installer non-interactively with explicit settings. Keep installation logic in the installer. The server requires no GitHub credentials, Git, or Go.
4. Install versioned files under the administrator-owned `/opt/pulsar/releases/<version>/`. Keep settings in `/etc/pulsar/`, mutable state in `/var/lib/pulsar-alerts/`, and local sockets in `/run/pulsar/`. Separate viewing permissions from alert credentials. Configure the viewing account and fixed exporter according to the [SSH requirements](access.md). Open no new network port.
5. Validate SSH configuration before applying it and keep an independent administrative session open. Register the systemd units, enable collector startup, and wait for a fresh local snapshot and a heartbeat at the external monitor. Check access separately with a restricted viewing key. Confirm that running the unchanged role again leaves applications running.
6. On an isolated VM, verify reboot without GitHub access, operation without connected clients, and simultaneous viewing from two terminals. Verify incident deduplication after restart.

## Client installation and additional devices

1. Install the verified client for the workstation’s OS and architecture in a trusted executable directory. Check for compatible system OpenSSH. Viewers need neither Ansible nor administrative access.
2. Complete [device enrollment](access.md#first-connection) on first launch. Register a separate public key for each additional computer. The server installation stays in place. For a new VM, install from the console, then add a profile. The Ansible role is planned.
3. The client initiates the connection. After key verification, SSH launches the exporter. It reads a local Unix socket and sends a snapshot and updates to the client. This channel accepts no control commands. Closing the window ends the session and exporter process. Full sampling ends with the last viewer. Configured health checks continue.

## Upgrades, rollback, and removal

- [ ] On staging, test the current and previous clients with the new agent and the reverse combinations. Prepare an intermediate release if necessary. Allow machines to upgrade independently.
- [ ] Upgrade one host at a time. Stage the new bundle alongside the previous version, check settings, atomically switch the `current` symlink, and restart only changed Pulsar services. Verify snapshot freshness, a new SSH session, and notifications.
- [ ] On failure, restore the previous symlink and compatible configuration, then repeat the checks. If the state format changes, test backward compatibility before release or prepare a separate rollback copy. Never run `git pull`, builds, or unverified installation scripts on the server.
- [ ] To remove a device, revoke its key and close its sessions. To retire an agent, arrange replacement alerting, disable notifications, close viewing access, stop services, and remove only Pulsar-owned settings. Obtain separate approval before deleting stored data.

## Console installation acceptance checks

- [ ] Test one-command installation on clean Linux VMs of both architectures without Ansible, Git, Go, or Pulsar. Cover root and sudo, Docker present and absent, the first snapshot, and automatic startup after reboot.
- [ ] Use test artifacts to verify failure on invalid manifest signatures, digest mismatches, interrupted downloads, unsupported platforms, and insufficient disk space. Never run an unverified file.
- [ ] Compare Ansible and console installations with matching parameters. Test repeat runs, confirm no new listening ports, and verify that SSH and neighboring services remain available. Test interrupted upgrades and rollback.

## Migrating managed services in development builds

Record the current release target, complete unit files, node ID, Docker option and each service's startup and runtime status before maintenance. Keep the prior verified package available. Run the new installer with the same options. The collector installer and the Telegram wizard each handle their own unit. Reconfiguring Telegram requires the separate delivery confirmation. Neither upgrade rewrites SSH policy.

Only exact previous or current regular unit files are accepted. A changed node, different Docker option, symlink or locally edited template requires administrator review. Check systemd drop-ins independently. On activation failure inspect the installer error, the restored files and service status. Verify a fresh snapshot after collector rollback. Do not retry blindly after a rollback error. For a planned downgrade, an older installer may reject the new template. Restore the matching trusted original under maintenance, reload systemd and use the matching package. Preserve any administrator changes separately. Disable alerts before returning to a build that lacks them.

Both services use private devices, namespace restrictions, a locked execution personality and a limit of 256 tasks per unit. The collector still needs visibility into other processes. CPU and memory ceilings and additional syscall filters require workload measurements and compatibility tests across target architectures, including Docker and Telegram. Hard limits can interrupt monitoring when the host is busy.
