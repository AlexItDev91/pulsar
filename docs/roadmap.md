# Pulsar development roadmap

The client and server programs share one Go module at `github.com/AlexItDev91/pulsar` and will ship in separate packages. The [local prototype](local.md) covers the first milestone and parts of the second. The diagram shows the target design.

```text
Workstation                     Linux server
pulsar ─── SSH ──────────────► exporter ◄── Unix socket ── collector
          read-only
                                optional host checks ──────► Telegram
```

The SSH arrow shows which side opens the connection. Snapshots travel from the server to the client. The viewing protocol accepts no control commands. Installing the client grants no administrative privileges. Installing the agent requires no changes to the monitored applications.

## 1. Protocol and terminal prototype

- [x] Define the protocol version, host and instance IDs, generation IDs, event sequence numbers, timestamps, units, and freshness. Distinguish unsupported metrics, missing samples, disabled checks, and measured zeros.
- [x] Build a synthetic stream to test navigation and [terminal views](monitoring.md). Cover server selection, filtering by issue, pausing, resizing, color-free output, and restoring the terminal on exit.
- [x] Test incompatible formats and message size limits. Reject unsupported messages without rendering terminal control sequences.

## 2. Collection and delivery

- [ ] Separate Linux and Docker data collection from health evaluation and presentation. Continue monitoring the host when Docker is absent.
- [ ] Share one snapshot across viewers and send numbered updates. Test container restarts, counter resets, shared volumes, and gaps after a disconnect.
- [x] Implement [restricted SSH access](access.md) for the alpha.
- [ ] Run acceptance checks on all three client platforms. Verify that two devices can be enrolled and revoked independently.

## 3. Host health and alerts

- [x] Share on-demand sampling across viewers. Stop full collection after the last disconnect.
- [x] Separate [host health](health.md) checks, incident state and optional Telegram delivery from viewing. Cover root disk capacity, inodes, pressure, OOM kills and reboot detection.
- [ ] Add independent checks for additional filesystems, unexpected read-only transitions and confirmed device I/O errors.
- [ ] Verify Telegram with an isolated channel, including reboot, delivery outage and credential rotation. Validate fixed thresholds against actual host workloads.

The host is observation-only. Application health, service supervision, remediation and external availability monitoring are outside Pulsar.

## 4. Packaging and acceptance

- [x] Build pinned installers and clients for the [public alpha](alpha.md).
- [ ] Complete acceptance testing for [installation with and without Ansible](installation.md). Cover repeat runs, rebooting offline, upgrades, and rollback.
- [ ] Compare identical workloads without the agent, with the agent, and with multiple viewers. Run at least three paired trials after warm-up and a 24-hour test for memory and disk growth. Report measurements separately from targets.
- [ ] Compare the received stream with the original measurements during normal operation and after a disconnect. Measure buffer exhaustion separately. Keep gaps visible when aggregating samples.
