# Pulsar client profiles and SSH access

For current commands, supported features and limitations, see the [alpha guide](alpha.md). The following sections describe the target design and acceptance criteria. Keep real profiles and keys out of the repository.

## Automatic key loading in the source client

The published alpha.1 binary supports agent mode only. Build the client from main for the new wizard. Run `pulsar server add` in a trusted local login. Choose **1** for automatic loading or **2** to keep using a preloaded agent, including hardware keys. Use a separate encrypted Ed25519 viewing key with a matching public file. Enter just the filename, for example `pulsar_lab` for `~/.ssh/pulsar_lab` and `~/.ssh/pulsar_lab.pub`. Verify both fingerprints and type `ENABLE` to opt in.

For an existing profile, run `pulsar server autoload lab` with its ID. Only the original viewing identity is accepted. A successful connection saves the filename in the protected profile. After login run `pulsar` as usual. OpenSSH may still prompt if a key store is locked. Pulsar never asks for a passphrase or reads private key contents.

- **macOS** uses Apple OpenSSH with `ssh-add --apple-use-keychain` for the selected key. Allow Keychain access during setup.
- **Windows** uses the system OpenSSH Authentication Agent. If needed, approve the UAC prompt to start the service and set automatic startup. Key loading runs as the signed-in user. To verify a missing key independently of its public companion, the client needs permission to create a temporary symbolic link. If unavailable, load the dedicated key once with Windows OpenSSH and select agent mode. Verify persistence after sign-in.
- **Linux** uses the user GCR agent socket where installed. Enable passphrase storage in the desktop prompt if available. Otherwise, a running login agent is required and OpenSSH may prompt once per session. A bare terminal without a login agent cannot provide persistent unlocking.

Use a trusted local agent. Automatic loading is disabled in detected SSH sessions. Programs with access to the agent may request signatures. The client can add a missing key again after an agent reset. To stop this, run `pulsar server autoload lab` and enter `OFF`. This does not clear an agent, reverse OS settings, erase stored passphrases or revoke server access. OS changes may persist even if the connection test fails. Disable automatic loading before reverting to alpha.1, which rejects unknown profile fields.

## Selecting a server

Run `pulsar` as a regular user on macOS, Windows, or Linux. Build the menu locally without attempting to log in to every server. These profiles are fictional.

```text
PULSAR     Select server                         READ ONLY
 1  eu-main              web-01       192.0.2.10
 2  eu-lab               web-02       lab.example.invalid
Number:
```

- **No profiles.** Start the enrollment wizard. With one profile, connect automatically. With several, choose a number at startup. Accept a shortcut such as `pulsar eu-main` only for a known profile ID.
- **Scope.** Each profile represents one machine. Show all its Compose projects within that profile. Project selection is a display filter. Enforce any visibility restrictions on the server before sending data.
- **Server identity.** The header shows the verified collector node ID and the configured SSH address. The installer defaults to the server hostname unless given `--name`. DNS names remain visible as entered. Nonstandard ports are included. The profile ID is a local alias for selection and CLI shortcuts.
- **Switching.** Press **S** to select a server. Selecting the current profile or pressing **Esc** keeps the connection open. Selecting another profile closes the old connection and starts a fresh session.
- **Disconnects.** In source builds, an interactive viewer with a standard Ed25519 key shows RECONNECTING when the SSH pipe closes. Each new session checks the original host pin and collector ID. After five consecutive empty sessions the viewer exits. Check connectivity, host pin, agent and exporter before restarting. FIDO keys and single-snapshot probes require manual retries. Invalid frames and unexpected collector IDs stop the viewer immediately. Lock-screen integration is pending.

## Local configuration

The collector runs on Linux. Before supporting another client platform, verify OpenSSH, the agent, terminal behavior, and file protection. Never silently change authentication methods for compatibility.

| Client | Pulsar directory | Protection |
|---|---|---|
| macOS | `~/Library/Application Support/Pulsar/` | Current user owns the directory. Use mode `0700` for directories and `0600` for files. |
| Ubuntu and other Linux distributions | `$XDG_CONFIG_HOME/pulsar/`, defaulting to `~/.config/pulsar/` | Same permissions as macOS. Require an absolute base path. |
| Windows | `%LOCALAPPDATA%\Pulsar\` | Use a local, non-roaming directory. Verify ownership and access control lists (ACLs). Exclude unrelated users and groups. |

Store only settings and public key material here. Protect files from tampering and unauthorized reads. Do not sync the directory across devices. Stop setup if permissions are unsafe or a path redirects outside the directory. Write updates atomically so an interrupted write cannot activate an incomplete profile.

| File | Contents |
|---|---|
| `<profile-id>.json` | Local alias, address, port, expected collector node ID, public keys and optional autoload filename |

Source builds ignore the legacy `Environment` field. New profiles omit it. No enrollment or file migration is needed for existing users. The older alpha.1 client requires that field and cannot load profiles saved by the new client.

### Private keys

Use a distinct key pair for each operator, device, and server combination. For production, prefer a compatible FIDO2 security key that requires user presence. The secret stays on the device. A local OpenSSH file may contain a key handle that is insufficient without the device. Test the exact combination of OpenSSH, agent, and token, including confirmation on reconnect. When policy requires hardware, block access from incompatible platforms.

Software keys require an explicit choice. Encrypt the Ed25519 private key with a dedicated passphrase and keep it in the user’s `.ssh` directory outside Pulsar. Use mode `0600` on Unix. On Windows, restrict the ACL to the owner and trusted system services. The operator unlocks the key with OpenSSH tools so the agent can sign requests. Test key lifetime and persistence across logout and reboot on every platform. Do not assume Windows clears the agent on logout or promise temporary storage without verification.

The client uses system OpenSSH and never reads a private key, stores a passphrase, or implements custom cryptography. Keep administrative, GitHub, and deployment keys separate. Prefer a dedicated agent or OS account for viewing. `IdentitiesOnly` limits which keys OpenSSH offers. Another process running as the same user may still request signatures from an accessible agent. Enable disk encryption and screen locking, and verify the binary’s origin. Agent key expiry does not end an active session.

## First connection

First launch opens the same wizard as `pulsar server add`. Allow cancellation before connecting. Automatic loading requires explicit confirmation. The profile is saved only after a successful connection.

1. **Prepare the server independently.** An administrator installs the exporter and restricts `pulsar-view` through a trusted provider console or an established deployment system. Keep existing SSH access boundaries and open no new port. If SSH requires a private network, connect the device to it first.
2. **Enroll the device.** The operator generates a dedicated key pair outside Pulsar using standard tools. The source client supports automatic loading or selection by fingerprint from an existing agent. Never request a private key or password. Display the selected public key and its SHA-256 fingerprint. The administrator verifies the fingerprint with the owner over a trusted channel and grants that key read-only access on the selected host.
3. **Verify the server.** Enter the local alias, address, port, and host ID. Paste the host public key from a trusted console or verified inventory. Display its SHA-256 fingerprint for comparison with the console. A key obtained solely from the new network address is insufficient. Offer no option to accept an unknown key. Avoid shared enrollment secrets and keep administrative credentials out of Pulsar.
4. **Test and save.** Use protected temporary files for the public settings. Verify the host before authenticating the operator. Open only the metrics stream and check the protocol version and host ID. Save the profile on success. Preserve existing settings on failure. Reusing a profile name must never replace a trusted key. Use the separate rotation procedure.
5. **Reconnect.** Select an enrolled profile. Hardware confirmation requires explicit operator action after disconnects. Never prompt repeatedly in the background. Quit before locking your device. After sleep, recheck the connection and snapshot freshness.

Capturing SSH traffic alone does not reveal the private key or a reusable password. If DNS or IP redirection leads to a different host key, the client refuses the connection. This protection depends on the integrity of the original trust source, both endpoints, and the host private key. Observers may still see addresses, timing, and traffic volume. If either endpoint may be compromised, suspend access and revoke credentials from an independent device.

## Connection requirements

1. Obtain the host public key through a trusted console or installation process. Independently verify its fingerprint and pin the key locally. After replacing a VM, verify the new fingerprint outside the new SSH session. Never accept unknown keys automatically.
2. Validate ownership and permissions, unique profiles, a valid DNS name or IP address, port, and short profile ID. Require a lowercase ASCII letter first and allow only lowercase ASCII letters, digits, and hyphens. Reject arbitrary SSH options, paths, commands, nested configuration, and secret fields. Never load profiles from a project directory.
3. Launch trusted system OpenSSH directly with an argument list and a verified absolute path. Typical locations are `/usr/bin/ssh` on macOS and Ubuntu and system OpenSSH under `System32` on Windows. Do not invoke a shell or search the current directory. Use `-F none`, `-T`, `BatchMode=yes`, `PreferredAuthentications=publickey`, `IdentitiesOnly=yes`, and the selected public identity file in a private temporary working directory. Set `StrictHostKeyChecking=yes`, a profile-specific `HostKeyAlias`, a dedicated `UserKnownHostsFile`, `GlobalKnownHostsFile=none`, and `UpdateHostKeys=no`. Confirm that local policy permits this trust store. Resolve mandatory system policy requirements with the administrator before installation.
4. Disable forwarding and session reuse with `ForwardAgent=no`, `ForwardX11=no`, `ClearAllForwardings=yes`, and `ControlPath=none`. Bound connection and disconnect detection times. Send no remote command and close the client’s input stream to SSH. Handle keystrokes locally.
5. Use an sshd `Match User` block for `pulsar-view`. Require `publickey` authentication, `ForceCommand` with the fixed exporter’s absolute path, `DisableForwarding yes`, `PermitTTY no`, and `PermitUserRC no`. The user cannot modify the exporter, authorized keys, or policies. Grant no sudo privileges, Docker group membership, or access to secrets, application logs, or the control socket. The exporter ignores `SSH_ORIGINAL_COMMAND` and accepts no client actions. Validate the policy before applying it and retain independent administrative access.
6. Read the permitted summary from a local Unix socket and send a versioned stream over SSH stdout. Pulsar requires no public port. Each viewer starts with a shared snapshot. Bound the queue and wait time for slow clients. Report gaps and resume with a fresh snapshot. The console provides live viewing without durable delivery acknowledgments.
7. Validate the version, expected host ID, sequence, message sizes, and types. Treat server names and messages as untrusted text. Strip terminal control sequences and bound line length and snapshot size. Keep raw stderr out of the TUI. Exclude process environments, command arguments, request contents, tokens, and raw logs from the stream.

Check the target versions of the [OpenSSH client](https://man.openbsd.org/ssh), [ssh_config](https://man.openbsd.org/ssh_config), [sshd_config](https://man.openbsd.org/sshd_config), and [ssh-add](https://man.openbsd.org/ssh-add).

Key management references include [OpenSSH and FIDO](https://man.openbsd.org/ssh-keygen), [Windows OpenSSH](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh_keymanagement), and [initial host verification](https://man.openbsd.org/ssh-keyscan).

## Privilege separation

Run the collector, exporter, optional health service, and client separately. The client only receives data. Configured host checks continue when the workstation is off. The network stream cannot trigger restarts, change thresholds, silence alerts, or deploy software. Keep the Docker socket away from the exporter, including read-only mounts. Limit connections and resource use per stream. Exporter failure must leave other sessions, health alerts and applications running.

## Device loss and key rotation

- Track public keys by fingerprint, owner, device, and server. Log authentication successes and failures and stream openings and closures without recording stream contents.
- If a device is lost, use an independent administrative device to revoke its access on every server and in the Ansible configuration source. Terminate its active sessions. If attribution is uncertain, close all viewing sessions for the affected account. Check offline hosts before returning them to the production network. Review logs and other access held by the device.
- For planned rotation, authorize the new public key, confirm viewing works, revoke the old key, and close previous sessions. Update the verified host pin separately when rotating a host key. Reinstalling Pulsar never changes trust automatically.

## Acceptance checks before using production metrics

- [ ] Test macOS, Ubuntu, and Windows as a regular user. Cover clean installation, permissions, paths with spaces, interrupted enrollment, reboot, agent availability, and token behavior. Record versions, supported modes, and limitations.
- [ ] With test data, confirm rejection of a wrong host key before requesting a signature, a modified profile with unsafe permissions, and a client missing a required feature. Verify that configuration, diagnostics, and configuration backups contain no secrets.
- [ ] Test zero, one, and multiple profiles, selection without background logins, switching, exit, sleep, and network recovery. Ensure streams never mix.
- [ ] In isolation with test keys, verify authorized access, missing agents, expired credentials, revocation, and host replacement. Failure must never trigger a password prompt or selection of another key.
- [ ] Check effective client and server settings for the viewing account. Verify that only the metrics stream is available and Telegram credentials are inaccessible. Check administrative access separately.
- [ ] Use fixtures for valid, incomplete, oversized, and incompatible reports. Verify safe text rendering and secret exclusion. Compare resource use with one viewer, multiple viewers, a slow client, and no connection.

## Viewer limits in development builds

The Linux exporter admits four simultaneous streams per authenticated public key. The collector still accepts at most 16 subscribers in total, including local socket readers. A short probe occupies a slot too. After a disconnect, allow time for the exporter to notice the closed connection. The limits govern concurrent streams, not SSH login attempts.

Fresh enrollment enables `ExposeAuthInfo yes` only inside the managed `Match User pulsar-view` block. The exporter reads the public identity supplied by OpenSSH. It rejects unreadable or malformed authentication records. It does not use a client-supplied profile name for accounting.

On an older installation without authentication records, all keys share four slots. Upgrading the collector or adding another key does not rewrite the old policy. To split the limit, use a trusted administrative console, keep an independent session open and save a copy of the current configuration. Only for the original managed block at the end of `/etc/ssh/sshd_config`, append the following line immediately after `    PermitUserRC no`.

```text
    ExposeAuthInfo yes
```

Check `sudo sshd -t` and inspect `sudo sshd -T -C user=pulsar-view,host=localhost,addr=127.0.0.1` for the expected restrictions and `exposeauthinfo yes`. Restore the saved file on validation failure. Reload the active SSH service and verify both a new administrative login and a viewer connection before closing the original session. If the daemon lacks support, keep the legacy configuration.

## Retrying enrollment after an SSH policy conflict

First enrollment validates the restricted configuration and reloads SSH before creating the viewer with a disabled login shell. It verifies the effective policy again after account creation because group membership can change the applicable rules. If this check fails, the managed configuration and backup remain in place. The account retains `nologin` and receives no viewing key. Review the conflicting rules with the server administrator. Preserve any intentional restrictions. After validating and reloading the corrected policy, repeat `authorize` from the trusted console.
