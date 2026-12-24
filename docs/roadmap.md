# Pulsar development roadmap

The client and server programs share one Go module at `github.com/AlexItDev91/pulsar` and will ship in separate packages. The [local prototype](local.md) covers the first milestone and parts of the second. The diagram shows the target design.

```text
Workstation                     Linux server
pulsar ─── SSH ──────────────► exporter ◄── Unix socket ── collector
          read-only                                         │
                                    checks and events ──────┼─► alerts
                                                            └─► local policy → recover
```

The SSH arrow shows which side opens the connection. Snapshots travel from the server to the client. The viewing protocol accepts no control commands. Installing the client grants no administrative privileges. Installing the agent requires no changes to the monitored applications.

## 1. Protocol and terminal prototype

- [x] Define the protocol version, host and instance IDs, generation IDs, event sequence numbers, timestamps, units, and freshness. Distinguish unsupported metrics, missing samples, disabled checks, and measured zeros.
- [x] Build a synthetic stream to test navigation and [terminal views](monitoring.md). Cover server selection, filtering by issue, pausing, resizing, color-free output, and restoring the terminal on exit.
- [x] Test incompatible formats and message size limits. Reject unsupported messages without rendering terminal control sequences.

## 2. Collection and delivery

- [ ] Separate Linux, Docker, and application data collection from health evaluation and presentation. Continue monitoring the host when Docker is absent.
- [ ] Share one snapshot across viewers and send numbered updates. Test container restarts, counter resets, shared volumes, and gaps after a disconnect.
- [ ] Collect task start and finish times, poll outcomes, the age of the oldest ready job, and the number of pending jobs. Distinguish an empty successful poll from a missing report. Exclude job payloads.
- [x] Implement [restricted SSH access](access.md) for the alpha.
- [ ] Run acceptance checks on all three client platforms. Verify that two devices can be enrolled and revoked independently.

## 3. Checks and alerts

- [ ] Define the applicable subjects, required observations, and violation condition for each check. Implement independently selectable strategies behind a shared interface. Test violations, healthy cases, and incomplete evidence separately.
- [ ] Evaluate process liveness, dependency readiness, and actual progress separately. Configure thresholds and how long a condition must persist per host and service.
- [ ] Group related signals into incidents. Include the affected resource, time, observed value, threshold, impact, and actions taken. Support acknowledgments, time-limited maintenance windows, and recovery notices.
- [ ] Send a periodic heartbeat to an external monitor. Verify independent alert delivery when the entire host goes offline and when the primary notification channel fails.

## 4. Limited recovery

- [ ] Start in observation-only mode. Leave exited processes to their service supervisor. For a suspected hang, check local health, dependency availability, and maintenance status.
- [ ] Allow only predefined actions on specific services. Exclude forced restarts of data stores and one-off jobs. Recheck the instance ID immediately before acting.
- [ ] Preserve retry limits across reboots. Block intervention when observations are stale or a deployment or data restore is in progress. Notify the operator if recovery fails.

## 5. Packaging and acceptance

- [x] Build pinned installers and clients for the [public alpha](alpha.md).
- [ ] Complete acceptance testing for [installation with and without Ansible](installation.md). Cover repeat runs, rebooting offline, upgrades, and rollback.
- [ ] Compare identical workloads without the agent, with the agent, and with multiple viewers. Run at least three paired trials after warm-up and a 24-hour test for memory and disk growth. Report measurements separately from targets.
- [ ] Compare the received stream with the original measurements during normal operation and after a disconnect. Measure buffer exhaustion separately. Keep gaps visible when aggregating samples.
