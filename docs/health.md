# Host health and Telegram

## Scope and implementation status

Pulsar observes Linux host health. It never cleans storage, restarts workloads or changes their configuration. High CPU, RAM occupancy, disk throughput, network traffic, individual processes and optional container statistics are diagnostic context only. A busy host may be doing useful work. Website availability, DNS, TLS, job progress, service expectations and intentional container stops belong to other tools. An independent external observer is required to detect an unreachable or powered-off host.

1. The socket hub starts one full sample immediately and targets 2.5 seconds between samples for up to 16 simultaneous viewers. The last disconnect ends sampling and releases idle Docker connections. Rate baselines reset on resume.
2. A separate optional service checks Linux host health every 30 seconds, including while viewing. It reads filesystem and kernel counters without scanning processes or contacting Docker.
3. The installed setup wizard tests Telegram delivery before activation. Only the alert service needs outbound network access. The collector stays restricted to Unix sockets.
4. Planned work covers additional local mounts, unexpected transitions to read-only on writable filesystems and confirmed block I/O errors. Intentional read-only mounts and high throughput alone must never trigger alerts.

Without viewers or configured alerts there is no periodic metric collection. The socket listener stays available. A local probe counts as a viewer. Pausing the UI keeps its connection open. An SSH exporter can take another write to notice a disconnect. The first sample after idle has no interval rates. Only sampled process rankings from the last five minutes are eligible for replay. Idle gaps cannot be reconstructed. Direct stdout streaming counts as continuous demand.

## Enable Telegram on the server

Source builds only. The published alpha.1 installer does not include these features. Use a packaged Linux build from this revision on a test host with systemd 247 or newer, trusted CA certificates, DNS and outbound HTTPS to api.telegram.org. No inbound port or client configuration is required. This is optional and separate from SSH enrollment.

1. Create a dedicated bot with [@BotFather](https://t.me/BotFather) using `/newbot`. Keep its token private. Create a private alerts channel and grant the bot administrator permission to [post messages](https://core.telegram.org/bots/api#chatmemberadministrator). Grant no unrelated permissions.
2. Obtain the numeric channel ID from your trusted Telegram tooling. For a private channel with a copied post link of the form `https://t.me/c/1234567890/42`, the ID is typically `-1001234567890`. Verify the destination through the test below. A public channel can also use its @username. Prefer a private channel with a stable numeric ID.
3. On the server, in a trusted interactive terminal, run the installed wizard.

   ```sh
   sudo /opt/pulsar/current/installer telegram
   ```

4. Enter the channel ID, then paste the token at the hidden prompt. Never put it in a command, client profile, support chat or screenshot. Type `TEST` to send one [Telegram message](https://core.telegram.org/bots/api#sendmessage) with the OS hostname. Check the actual channel before typing `ENABLE`. Canceling or failing the test leaves the previous configuration in place.
5. Check the service and journal. Verify both after upgrading. Rerun the same wizard to rotate credentials. Revoke a compromised token through BotFather.

   ```sh
   sudo systemctl status pulsar-alerts
   sudo journalctl -u pulsar-alerts -n 30
   ```

Disable periodic checks and delivery with `sudo systemctl disable --now pulsar-alerts`. This retains local settings and incident state. Use `sudo systemctl enable --now pulsar-alerts` to resume. Stop and disable before rolling back to a build without alert support. After switching compatible builds, restart the enabled alerts service to load the new code.

The installer stores the token and destination in plaintext in root-owned `/etc/pulsar/telegram.json` (0600). Protect backups accordingly. The dedicated service receives a private copy through [systemd credentials](https://man7.org/linux/man-pages/man5/systemd.exec.5.html). The collector, exporter and viewing client have no access to it. Telegram receives the OS hostname, timestamps and affected system metrics. No process arguments, Docker metadata or SSH credentials are sent.

## Activation and rollback

Use the installed executable after installing the server bundle. The wizard refuses to initialize an empty installation directory or configure a different installed version. The service reports readiness to systemd after loading its credentials and incident state. A successful test message alone does not establish service readiness.

If activation fails, the wizard attempts to restore the previous credentials and startup state. A previously stopped service should remain stopped. If restoration fails, inspect the journal and the status of both `systemctl is-active pulsar-alerts` and `systemctl is-enabled pulsar-alerts` before retrying. Do not post the configuration file in diagnostics. After changing channels, pending alerts can reach the new destination.

## Current rules and limits

| Observation | Trigger | Recovery |
|---|---|---|
| Available blocks on / (unprivileged allocation) | Warning below 15%, critical below 5% | Above 20% |
| Free inodes on / | Warning below 15%, critical below 5% | Above 20% |
| Linux [memory PSI](https://docs.kernel.org/accounting/psi.html) | Full stall avg60 at least 10% | Below 5% |
| Kernel oom_kill counter | Increase within one observed boot | One event |
| Boot ID | Change from saved baseline | One informational event |

These are initial fixed thresholds. Space and inode incidents retain their highest severity until recovery. The first valid observation establishes each counter baseline. Missing metrics cannot clear an incident. A service restart alone does not count as a reboot. Only the root filesystem is covered. Separate data volumes, I/O errors and read-only transitions are still pending.

Send at detection or escalation, repeat an unresolved condition after 30 minutes and report recovery once. No one-second incident mode. The service batches concurrent alerts, keeps the latest pending alert and recovery per rule, and retries on subsequent checks subject to Telegram backoff. Repeated events during outages can coalesce. A failed delivery never disables monitoring. Check the journal if the bot goes silent.

Only changed state is written to the private systemd state directory for pulsar-alerts. The file contains incident data and baselines, no token. Delivery is best effort. A crash between acceptance and saving state can duplicate a message. If the disk is full, delivery is still attempted but state may be lost after restart. An offline server cannot deliver its own outage alert.

## Diagnosing degraded checks

The wizard and the alerts daemon each warn once at startup if Linux memory pressure data is missing or malformed. The other rules still run. An unavailable reading cannot confirm recovery. Check `/proc/pressure/memory` and the service journal.

If the incident file contains invalid JSON or a null state, the daemon preserves a private copy named `incidents.json.corrupt-*` beside it, logs a warning and starts with empty state. A persistent incident may therefore be reported again. Inspect archived copies locally. Read and archival errors still stop startup to avoid discarding evidence. During Telegram reconfiguration, an activating service counts as running for rollback.
