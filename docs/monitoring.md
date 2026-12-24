# Pulsar terminal and metrics

Proposed layout for a Unicode terminal. All readings are fictional.

```text
 ██████▖  ██   ██  ██       ▟█████▌   ▟███▙   ██████▖
 ██   ██  ██   ██  ██       ██       ██   ██  ██   ██
 ██████▘  ██   ██  ██       ▝█████▖  ███████  ██████▘
 ██       ██   ██  ██            ██  ██   ██  ██  ▜█▙
 ██       ▝█████▘  ███████  ▐█████▘  ██   ██  ██   ██

 eu-main      uptime 2d 04h        ● LIVE      1s
 CPU   ━━━━━┄┄┄┄┄┄┄  42%       ▂▂▁▂▅▆▄▃▂▃▃▅▇▅▃
 RAM   ━━━━━━━┄┄┄┄┄  58%       ▃▃▃▄▄▄▄▄▄▅▅▅▄▄▄
 DISK  ━━━┄┄┄┄┄┄┄┄┄  25%       120 GiB free

 PROJECT            STATE        CPU       RSS
 › example-prod     ▲ LAG         9%       820 MiB
   example-lab      ● OK          1%       190 MiB

 ↑↓ select   Enter open   h host   s servers   q quit
```

Use a large turquoise-to-purple wordmark on wide screens and a compact title in smaller windows. Keep text and status symbols legible without color.

## Process rankings (source builds after alpha.1)

The overview and process screens show the collector’s own PID, CPU and resident memory on a separate line, even at zero CPU. The collector identifies itself by PID during the existing Linux process scan and reports the display name `pulsar-collector`. Rankings keep their normal order. The line follows the selected historical or paused sample. Older collectors omit it. CPU reflects one interval and can alternate between zero and one percent on a single core. Measure sustained overhead over longer intervals. The line excludes SSH and the per-connection exporter.

The overview stacks the ten CPU leaders above the ten resident memory (RAM) leaders. Each row shows the process name, PID, CPU share and memory. At 104 columns by 24 rows both lists fit beside the host metrics. When space is limited, **T** cycles through the ranking pages.

Press **P** to see the current process list. **Up/Down** scroll, **M** toggles CPU and memory sorting, and **Space** freezes or resumes the list. PPID identifies the immediate parent. Its name is resolved from the same snapshot when available. A shell can be the immediate parent of a scheduled job. The list includes idle processes. Above 2,048 visible processes the collector reserves ten slots for memory leaders, fills the remaining slots by CPU and marks the snapshot PARTIAL. The list is sent with the current frame only. Older collectors with rankings open the top-five view instead.

Historical samples retain only the five CPU and five memory leaders, never the entire list. CPU is the share of total host CPU time over the sampling interval, including all cores in the denominator. RAM in the process tables is resident memory (RSS) in bytes, displayed in MiB or GiB. Shared pages can count towards several processes. The historical top CPU list omits zero deltas. A first observation can report RSS before CPU is known. The overview keeps the current disk gauge and charts read and write throughput.

Use **Left/Right** to inspect adjacent samples, **Page Up/Down** for ten samples, **Home** for the oldest, **k** for the highest host CPU sample, **l** for live data, and **b** to return. Times are UTC. The peaks table selects the highest host CPU sample in each ten-second interval, showing the leading observed process at that moment. Host load may also include interrupt time, steal and work that finished between observations.

The Linux collector reads numeric /proc directories and stat counters once per collection cycle. It uses PID and start ticks to distinguish process instances. It sends a sanitized kernel name, PID, PPID, start ticks, host CPU share and RSS. It never reads command arguments or environment variables. Identical interpreter names may represent different applications. Restricted visibility and short-lived processes can leave gaps. A task that starts and exits between samples can be missed. Leaving a ranking does not prove exit.

The socket keeps up to 300 samples from the last five minutes in RAM across viewer disconnects. Restarting the collector clears this window. A fresh viewer receives recent rankings with the initial snapshot, then one update per frame. The oldest history is trimmed if needed to fit the frame limit. The stdout pipeline retains history only in the connected client. Older collectors omit the optional fields.

## Host and Docker container views

Show the host summary above the project list on startup. Press `h` for host details. Use the arrow keys to select a row and Enter to open a project, then a container instance. Press `b` to go back, Space to pause the display while collection continues, and `q` to quit.

A server can host multiple deployment environments. Add the optional Docker label `pulsar.environment=staging` to each service in a deployment. Source builds group containers by Compose project and environment and show the label beside the project and container names. Unlabeled containers stay in their own project group without an environment suffix. Labels must use 1–128 ASCII letters, digits, dots, underscores or hyphens. Invalid labels are ignored. Pulsar does not read application configuration files to infer the environment.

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

Display colored utilization bars and 30-second sparklines using ▁▂▃▄▅▆▇█ with exact values and units alongside. Label the time window and scale. Use a fixed 0–100% range for host CPU, memory and disk usage. Compute each percentage against the capacity at the time of that sample. Only disk and network transfer rates scale to the visible peak. A dot marks zero utilization, a full block marks 100%, and ↑ (ASCII ^) marks project or container CPU above one logical core. Leave gaps where data is missing. Use turquoise and purple to distinguish input and output. Pair green, amber, and red states with symbols and text. Support `NO_COLOR`, ASCII, resizing, and 80×24 terminals. Offer details by keystroke when space is limited. Redraw only changed lines and restore the cursor and input mode on exit.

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

Read numeric OS and cgroup counters every second. Use Docker events for starts, exits, and state changes. Reconcile the full inventory on startup and after reconnecting. Mark intervals that cannot be verified. Check applications every 10 seconds, spreading requests across the interval. Reuse an existing check result when its meaning and freshness match. Avoid spawning a shell, `docker exec`, or a separate command per sample. Avoid full scans of tables, directories, or logs. Have workers report their own outcomes without making application requests wait for the monitoring network.

### Delivery

Define a source, unit, precision, interval, and freshness limit for each metric. Preserve every sample at that precision and every received event. Exclude raw requests, job payloads, secrets, and personal data.

The exporter reads a shared stream from a Unix socket and sends it to the client over SSH. Start each session with a numbered snapshot. Follow it with changes and confirmation that unchanged values were measured successfully. Report object removal, counter resets, source restarts, and transitions to `unknown`. Stop rendering when the console closes. Send only availability signals and incidents to the external alerting service.

### Disconnections

If a dedicated archival subscriber is added, track sequence numbers per source and generation. Acknowledge contiguous ranges after storage. Batch updates once per second and send urgent alerts immediately through an independent channel. Retry unacknowledged items and deduplicate them. Bound memory and disk queues using the measured peak byte rate and agreed offline duration.

Slow clients must never block collection. On buffer exhaustion, report the missing range and send a fresh snapshot. The snapshot restores current state while missed events remain visible as a gap. After abrupt shutdown, mark the gap from the last acknowledged position. Block automatic intervention based on incomplete data.

### History

Keep size-limited one-minute aggregates for seven days, including minima, maxima, sample counts, and gaps. Use these aggregates for historical views. Preserve original samples until delivery is acknowledged where acknowledgments apply. Long-term storage of every one-second reading and an external destination for the full stream remain open decisions.
