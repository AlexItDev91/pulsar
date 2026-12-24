# Host health and Telegram

## Scope and implementation plan

Pulsar observes Linux host health. It never cleans storage, restarts workloads or changes their configuration. High CPU, RAM occupancy, disk throughput, network traffic, individual processes and optional container statistics are diagnostic context only. A busy host may be doing useful work. Website availability, DNS, TLS, job progress, service expectations and intentional container stops belong to other tools. An independent external observer is required to detect an unreachable or powered-off host.

1. Let the socket hub own viewer lifetime. Start one full sample immediately and target 2.5 seconds between samples for any number of subscribers. Stop at the last disconnect. Reset rate baselines on resume. Check two viewers, disconnect, resume and shutdown.
2. Run an optional independent host health service every 30 seconds, including while viewing. Start with available blocks and inodes on the root filesystem. Separate Linux observations, individual rules, incident state and delivery. Check boundary values, missing data, restart and failed delivery.
3. Configure Telegram locally through the installed server installer. Test delivery before enabling. Verify redaction, permissions and failure behavior. Keep the collector restricted to Unix sockets.
4. Extend coverage to additional local mounts, unexpected transitions to read-only on writable filesystems, confirmed block I/O errors, kernel OOM kills, sustained memory pressure and host reboots. Distinguish missing counters from zero, boot ID changes from service restarts and intentional read-only mounts from failures. Do not infer errors from throughput or memory occupancy.

Without viewers or configured alerts there is no periodic metric collection. The socket listener stays available. A local probe counts as a viewer. Pausing the UI keeps its connection open. An SSH exporter can take another write to notice a disconnect. The first sample after idle has no interval rates. Only sampled process rankings from the last five minutes are eligible for replay. Idle gaps cannot be reconstructed. Direct stdout streaming counts as continuous demand.
