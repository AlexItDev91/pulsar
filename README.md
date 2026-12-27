<p align="center">
  <img src="docs/brand/pulsar.svg" width="112" height="112" alt="">
</p>
<h1 align="center">Pulsar</h1>

Pulsar monitors Linux servers from the terminal. It runs directly on the host without Docker. A local collector tracks CPU, memory, disk usage, disk I/O and network traffic. A read-only SSH client displays the results on macOS, Windows or Linux. Container metrics are optional.

**Status — public alpha for disposable test machines.** [Download v0.1.0-alpha.1](https://github.com/AlexItDev91/pulsar/releases/tag/v0.1.0-alpha.1) and follow the [verification and SSH setup guide](docs/alpha.md). The collector runs under systemd. The published alpha.1 build has no alerts.

**Source builds** share a full snapshot every 2.5 seconds while connected. With no viewers the collector waits. Optional [Telegram host health alerts](docs/health.md) run independently every 30 seconds. Pulsar never restarts workloads or checks websites.

Run `pulsar install-command` on a verified release client. Paste the output into the Linux server console. After installation, run `sudo /opt/pulsar/current/installer authorize` there and `pulsar server add` on the workstation. Use a dedicated viewing key. Docker monitoring requires an explicit opt-in.

The source client also supports [automatic viewing key loading](docs/access.md#automatic-key-loading-in-the-source-client) after login on macOS, Windows and Linux. This feature is newer than alpha.1.

Source builds also show [top processes and recent CPU peaks](docs/monitoring.md#process-rankings-source-builds-after-alpha1) with a matching Linux collector. Press **P** for the live process list ordered by name and PID, **K** for peak CPU, **Left/Right** to browse samples and **L** to return from history. **S** opens the server list without disconnecting. Press **Esc** to return.

## Screenshots

These screenshots use fictional server profiles and synthetic metrics. Some navigation labels have changed since capture.

**Server overview** — track CPU, memory, disk I/O and network traffic alongside the ten busiest processes by CPU and the ten largest by resident memory. The brief CPU spike appears in red while the [live host status](docs/monitoring.md#live-host-status) stays green.

![Pulsar dashboard showing LIVE HEALTHY, a brief CPU spike and stacked CPU and RAM rankings](docs/screenshots/overview.png)

**Critical host** — the root disk is 96% full, so the header immediately turns CRITICAL. RAM usage at 90% appears in amber. The CPU gauge turns red at 98.6%, but a short spike alone would not trigger CRITICAL.

![Pulsar dashboard showing LIVE CRITICAL with red CPU and disk gauges, an amber RAM gauge and color-coded history](docs/screenshots/critical.png)

**Docker containers** — with Docker monitoring enabled, source builds show all containers by default. Press **G** to group them by project or **A** to return to all containers. Each row shows the container state, CPU usage, memory and the last 30 CPU samples. Here, one scheduler is stopped while the host remains healthy.

![Pulsar dashboard with seven running Docker containers and one stopped scheduler, CPU trends and memory usage](docs/screenshots/docker.png)

**Container details** — select a container and press **Enter** to see six gauges and up to 30 samples for CPU, RAM, disk reads and writes, and incoming and outgoing traffic. Here, `atlas-api-1` uses 57% of its 1 GiB memory limit. Each transfer bar shows the current rate against its own [automatic scale](docs/monitoring.md#host-and-docker-container-views). Disk scales start at 10 MiB/s and network scales at 10 Mb/s. Each grows only when its rate exceeds the current ceiling. Press **B** to return to the list.

![Pulsar detail view for atlas-api-1 with six gauges and history graphs for CPU, RAM, disk I/O and network traffic](docs/screenshots/container.png)

**Process monitor** — press **P** to browse processes and their parents. The default order is alphabetical, with equal names ordered by PID. Press **M** to cycle through CPU, RAM and name. The active sort header is gold.

![Pulsar processes sorted by name and PID, with a gold Process header, parent processes, CPU usage and memory](docs/screenshots/processes.png)

**Server selection** — press **S** to browse saved profiles. **Current** marks the active connection. Use **↑/↓** to select a server, **Enter** to connect or **Esc** to return without switching.

![Pulsar server selection with MyServer marked Current and WebServer01 highlighted](docs/screenshots/servers.png)

## Try it locally

With Go 1.26 or later, run the terminal demo from the repository root. It opens no network connections.

```sh
go run ./cmd/pulsar --demo
```

Use the arrow keys and Enter to inspect a container. Press **g** to browse by project. Press **b** to go back, **h** for the host, **a** for all containers, **i** to toggle the stopped container filter, **s** to select a demo server, **Space** to pause the display, and **q** to quit. Use `--ascii` for plain glyphs and set `NO_COLOR` to disable color.

### Linux host

```sh
go build -o ./collector ./cmd/collector
go build -o ./pulsar ./cmd/pulsar
./collector --stdout | ./pulsar --stdin
```

Run the collector on the Linux host for host-level counters. On macOS, Docker metrics are available but Linux host metrics are not. Use [the local testing guide](docs/local.md) for shared snapshots, offline checks, and current measurement limits.

### Optional container monitoring on macOS or Linux

Build both binaries and run the collector from a trusted local account that already has permission to use Docker.

```sh
go build -o ./collector ./cmd/collector
go build -o ./pulsar ./cmd/pulsar
./collector --docker /var/run/docker.sock --stdout | ./pulsar --stdin
```

For Docker Desktop on macOS, the socket may be at `$HOME/.docker/run/docker.sock`. The prototype uses a local Unix socket directly and does not resolve Docker contexts. Only the collector needs access to the Docker API. It issues read requests, but access to the socket itself is privileged. Do not expose it over a network or grant access to untrusted users. The dashboard can display local project and container names.

## How it works

1. An administrator installs a verified bundle in a Linux terminal. The Ansible workflow is a proposal.
2. An operator registers a public key for read-only access and verifies the server’s identity through a trusted channel.
3. The operator runs `pulsar`, selects a server, and opens the overview. From there, they can inspect processes, projects and containers.
4. When the last client exits, full sampling stops. Only explicitly enabled host health checks continue.

## Documentation

- [Unreleased changes and upgrade notes](CHANGELOG.md)
- [First stable release readiness and compatibility](docs/readiness.md)
- [Architecture, permissions, and development roadmap](docs/roadmap.md)
- [Terminal layout, metrics, data delivery, and resource budget](docs/monitoring.md)
- [First connection, multiple servers, and SSH access](docs/access.md)
- [Builds, one-command installation, upgrades, and rollback](docs/installation.md)

[MIT license](LICENSE)
