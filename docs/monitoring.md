# Pulsar terminal and metrics

Proposed layout for a Unicode terminal. All readings are fictional.

```text
 ██████▖  ██   ██  ██       ▟█████▌   ▟███▙   ██████▖
 ██   ██  ██   ██  ██       ██       ██   ██  ██   ██
 ██████▘  ██   ██  ██       ▝█████▖  ███████  ██████▘
 ██       ██   ██  ██            ██  ██   ██  ██  ▜█▙
 ██       ▝█████▘  ███████  ▐█████▘  ██   ██  ██   ██

 eu-main / 192.0.2.10               LIVE  HEALTHY
 CPU   ━━━━━┄┄┄┄┄┄┄  42%       ▂▂▁▂▅▆▄▃▂▃▃▅▇▅▃
 RAM   ━━━━━━━┄┄┄┄┄  58%       ▃▃▃▄▄▄▄▄▄▅▅▅▄▄▄
 DISK  ━━━┄┄┄┄┄┄┄┄┄  25%       120 GiB free

 DOCKER CONTAINERS    STATE        CPU       MEMORY
 › example-prod-api   UP            9%       820 MiB
   example-lab-db     UP            1%       190 MiB

 ↑↓ select   Enter open   h host   s servers   q quit
```

Use a large turquoise-to-purple wordmark on wide screens and a compact title in smaller windows. Keep text and status symbols legible without color.

## Live host status

The client colors host labels, gauge bars and readings immediately. Each CPU and RAM graph sample keeps its own color. The header summarizes the highest sustained CPU level or current RAM or disk level, including while browsing the live process list.

| Host metric | Amber from | Red from | Header timing |
|---|---:|---:|---|
| CPU | 80% | 95% | WARNING after 30 continuous seconds at or above 80%. CRITICAL after two continuous minutes at or above 95%. |
| RAM used | 80% | 95% | Immediate |
| Root disk used | 85% | 95% | Immediate |

A brief CPU spike can turn the gauge red while the header stays green. The client starts timing at the first qualifying snapshot. A drop below a threshold resets that timer. Missing CPU readings, sequence gaps, a changed collector, non-increasing timestamps or more than 10 seconds between frames reset both timers. Repainting the screen cannot advance them.

HEALTHY means the three metrics are available and no header threshold has been met. UNKNOWN indicates incomplete data unless another reading already warrants WARNING or CRITICAL. Paused, historical and stale views omit the live badge. The status uses host data only. It adds no polling and does not change [Telegram alert rules](health.md).

## Process rankings (source builds after alpha.1)

The Linux collector identifies its own PID during the existing process scan and shows up as `pulsar-collector` in the regular process list. It competes for ranking slots like every other process.

The overview stacks the ten CPU leaders above the ten resident memory (RAM) leaders. Each row shows the process name, PID, CPU share and memory. At 104 columns by 24 rows both lists fit beside the host metrics. When space is limited, **T** cycles through the ranking pages.

Press **P** to see current processes in case-insensitive name order, then by ascending PID. Press **M** to cycle through CPU, RAM and name. The active sort header is gold. Reopening the list resets the order to name. Overview rankings always follow CPU and RAM. **Up/Down** scroll and **Space** freezes or resumes the list. In history, **L** returns to the latest snapshot. PPID identifies the immediate parent. Its name is resolved from the same snapshot when available. A shell can be the immediate parent of a scheduled job. The list includes idle processes. Above 2,048 visible processes the collector reserves ten slots for memory leaders, fills the remaining slots by CPU and marks the snapshot PARTIAL. The list is sent with the current frame only. Older collectors with rankings open the top-five view instead.

Historical samples retain only the five CPU and five memory leaders, never the entire list. CPU is the share of total host CPU time over the sampling interval, including all cores in the denominator. RAM in the process tables is resident memory (RSS) in bytes, displayed in MiB or GiB. Shared pages can count towards several processes. The historical top CPU list omits zero deltas. A first observation can report RSS before CPU is known. The overview keeps the current disk gauge and charts read and write throughput.

Use **Left/Right** to inspect adjacent samples, **Page Up/Down** for ten samples, **Home** for the oldest, **k** for the highest host CPU sample, **l** for live data, and **b** to return. Times are UTC. The peaks table selects the highest host CPU sample in each ten-second interval, showing the leading observed process at that moment. Host load may also include interrupt time, steal and work that finished between observations.

The Linux collector reads numeric /proc directories and stat counters once per collection cycle. It uses PID and start ticks to distinguish process instances. It sends a sanitized kernel name, PID, PPID, start ticks, host CPU share and RSS. It never reads command arguments or environment variables. Identical interpreter names may represent different applications. Restricted visibility and short-lived processes can leave gaps. A task that starts and exits between samples can be missed. Leaving a ranking does not prove exit.

The socket keeps up to 300 samples from the last five minutes in RAM across viewer disconnects. Restarting the collector clears this window. A fresh viewer receives recent rankings with the initial snapshot, then one update per frame. The oldest history is trimmed if needed to fit the frame limit. The stdout pipeline retains history only in the connected client. Older collectors omit the optional fields.

## Host and Docker container views

With Docker monitoring enabled, the dashboard opens on **Docker Containers**. Select a container with the arrow keys and press Enter for details. Press `g` to browse projects or `a` to show all containers. Press `i` to show only stopped containers or projects containing them. Press `p` for processes or `h` for host details. Press `b` to return to the same list with its filter intact. On the main list, `b` clears the filter. Space pauses the display and `q` quits.

The container detail screen retains up to 30 samples per container ID on the client, including samples received before opening the view. Narrow terminals show the latest samples that fit. CPU uses one logical core as 100%. The bar stops at one core while the number and graph distinguish higher usage. RAM uses the limit reported at each sample. When the limit is missing or zero, the usage value remains visible without a percentage. Memory colors follow the host RAM thresholds but do not change host status.

Each host and container has four independent transfer scales. Reads and writes start at 10 MiB/s each. Receive and transmit start at 10 Mb/s each. A higher valid sample raises only that scale to the observed value. The ceiling stays in memory even when the peak scrolls off the graph or the terminal is resized. A new connection starts fresh. A container that disappears from the inventory loses its history and ceilings.

A transfer bar and its graph share the same scale. In wide terminals, container details show the current rate followed by the ceiling. For example, after a read peak of 40 MiB/s, 20 MiB/s fills half the bar. These relative scales do not measure hardware saturation. Missing samples leave gaps. No extra Docker requests or calibration tests are needed.

A server can host multiple deployment environments. Add the optional Docker label `pulsar.environment=staging` to each service in a deployment. The projects view groups containers by Compose project and environment and shows the label beside the project and container names. Unlabeled containers stay in their own project group without an environment suffix. Labels must use 1–128 ASCII letters, digits, dots, underscores or hyphens. Invalid labels are ignored. Pulsar does not read application configuration files to infer the environment.

Provide an all-containers view that includes standalone containers, stopped instances, and containers that are restarting. Show the project, service, and instance ID. Keep the same instance selected when rows reorder.

| Resource | Host | Container |
|---|---|---|
| CPU | Overall and per-vCPU utilization, user, system, idle, I/O wait, steal time, 1/5/15-minute load averages, CPU pressure | Cores used, share of host capacity and configured quota, throttled time, process count |
| Memory | Total, available, used (total minus available), cache shown separately, swap usage, swap activity, memory pressure | Current cgroup usage and limit, anonymous memory, file cache, swap, memory pressure, and out-of-memory events. Label RSS separately. |
| Storage | Used and available space, usage percentage, inode consumption, growth, and forecast per filesystem | Writable layer and mounted volumes separately, quotas where available. Count a shared volume once and list every consumer. |
| Disk I/O | Read and write rates in MiB/s and IOPS, latency, queue depth, and busy time per device | Read and write rates in MiB/s and IOPS per device, plus I/O pressure. Keep device-wide latency at the host level. |
| Network | RX and TX in Mb/s, packets per second, errors, drops, and cumulative bytes with the measurement period per external interface | RX and TX by interface in the container’s network namespace, packets, errors, drops, and bytes. Mark host networking and shared namespaces as shared. |

Use Linux counters, [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html), [Pressure Stall Information (PSI)](https://docs.kernel.org/accounting/psi.html), and [Docker statistics](https://docs.docker.com/reference/cli/docker/container/stats/). For PSI, show the resource, scope (`some` or `full`), and time window.

- Compute rates from counter deltas divided by elapsed monotonic time. On the first sample or after a reset, show that the next interval is pending.
- Use `N/A` for unsupported metrics and `unknown` when a source becomes unavailable. Indicate missing quotas explicitly.
- Avoid double counting across bridges, virtual Ethernet pairs, and external interfaces. Separate external traffic from internal transfers. Label combined traffic when separation is impossible.
- Use available storage accounting or infrequent, timestamped measurements for layer and volume sizes. Never walk the filesystem every second.

Display colored utilization bars and 30-sample sparklines using ▁▂▃▄▅▆▇█ with exact values and units alongside. Label the time window and scale. Use a fixed 0–100% range for host CPU, memory and disk usage. Compute each percentage against the capacity at the time of that sample. Disk and network rates use the independent growing scales described above. A dot marks zero utilization, a full block marks 100%, and ↑ (ASCII ^) marks project or container CPU above one logical core. Leave gaps where data is missing. Use turquoise and purple to distinguish input and output. Pair green, amber, and red states with symbols and text. Support `NO_COLOR`, ASCII, resizing, and 80×24 terminals. Offer details by keystroke when space is limited. Redraw only changed lines and restore the cursor and input mode on exit.

## Resource budget and data completeness

Acceptance requires both complete observations and low overhead. These are preliminary targets for a test host with six environments, 4 vCPUs, and 8 GiB of RAM. Measurements are pending.

| Measurement | Target during normal operation |
|---|---|
| Background monitoring CPU | Average at most 1% of one vCPU over 15 minutes, equivalent to 9 CPU-seconds per 900 seconds |
| Background memory | Combined peak RSS of at most 64 MiB, including delivery buffers |
| Application impact at the same request rate | At most 1% increase in p95 HTTP latency and message delivery time, without additional errors or missed jobs |
| Completeness | Account for every expected source and field. Lose or double-count zero observations in tests within the designed buffer capacity. |

Also measure p99 latency, throughput, disk and network traffic, and work induced in Docker, applications, and databases. Agent CPU usage alone cannot capture total overhead. Measure open terminals separately while applying the same application impact target. During incidents, prioritize application requests and alert delivery. Notify the operator when the budget is exceeded.

### Collect once for all consumers

The first viewer starts full collection. All viewers share snapshots at a target interval of 2.5 seconds. The last disconnect ends sampling. Read the [health and Telegram guide](health.md) for background checks and history gaps. Avoid directory walks, shell commands and application probes.

### Delivery and history

The exporter reads a shared Unix socket and forwards numbered snapshots over SSH. Each connection starts with the latest active snapshot or a fresh baseline after idle. Slow viewers can skip frames without blocking other clients. Sequence gaps indicate skipped frames. No durable metric archive is maintained. Only the alert service persists incident state.
