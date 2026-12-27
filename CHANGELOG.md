# Changelog

## v0.1.0-alpha.2

Changes since [v0.1.0-alpha.1](https://github.com/AlexItDev91/pulsar/releases/tag/v0.1.0-alpha.1). The first stable release is still in preparation.

### Added

- Two dashboard rankings for the ten busiest processes and the ten largest by resident memory. Press **P** for the current process list or **K** to review host CPU peaks.
- Up to five minutes of recent process leaders in memory. A returning viewer receives available history, including previously observed processes that have since exited.
- Optional per-profile SSH key loading using the workstation's OpenSSH tools.
- Optional Linux host health checks and a separate Telegram setup wizard. See [coverage and limitations](docs/health.md).

### Changed

- Docker monitoring opens on individual containers. Press **Enter** for details, **G** to group by project and **I** to show stopped containers. Returning from processes or host details keeps the active filter visible.
- Full collection starts on demand and targets a 2.5-second interval shared across viewers. The last disconnect stops full sampling. Idle time has no new history.
- The header identifies the node and SSH address. Deployment environment labels belong to individual workloads. CPU and memory percentage graphs use a fixed scale.
- The server menu keeps the active connection open while choosing a profile. Returning to the same server preserves the session.

### Upgrade notes

- The stream remains at protocol version 1. Older collectors omit process data. Upgrade the collector to see process rankings.
- Back up public profiles before migration. Current clients ignore the legacy environment field. The alpha.1 client cannot read all new profiles. Preserve the previous client and matching profiles together.
- Reuse the same installer options on upgrade. Disable the optional alert service before returning to an older installer without alert support. See [release readiness](docs/readiness.md).

### Audit fixes

- Count mixed-case Docker block operations and retain processes with empty names.
- Preserve separate authorized key lines, allow enrollment retries after reload failures and limit concurrent streams per key. Older policies share a four-stream limit until [updated](docs/access.md#viewer-limits-in-development-builds).
- Recover from corrupt alert history, warn when memory pressure cannot be measured and require pressure below 5% for recovery. Allow token rotation during startup.
- Retry failed first installations and migrate exact managed service templates with rollback. See [migration guidance](docs/installation.md#migrating-managed-services-in-development-builds).

## v0.1.0-alpha.1

First public test build with a terminal client, Linux collector, restricted SSH viewing and a packaged systemd installer. See the [original setup guide](https://github.com/AlexItDev91/pulsar/blob/v0.1.0-alpha.1/docs/alpha.md).
