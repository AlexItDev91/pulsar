# Local prototype testing

The local testing workflow is for a trusted development machine. It makes no system configuration changes. See [the alpha guide](alpha.md) for SSH tests. Do not deploy it as a production service or use it for automatic recovery.

## Validate a snapshot

From the repository root, build the collector and terminal as described in the [README](../README.md). Check the stream without a terminal using a single JSON snapshot.

```sh
./pulsar --demo --once
./collector --stdout | ./pulsar --stdin --once
```

The reader exits after one frame. A producer may receive a broken pipe when it next writes. Rates need two successful observations. The first snapshot therefore has no rates.

## Share one collector between viewers

On Linux or macOS, use a fresh, private directory. Run these commands in the first terminal and note the printed path.

```sh
run_dir=$(mktemp -d)
printf '%s\n' "$run_dir/metrics.sock"
./collector --name local --socket "$run_dir/metrics.sock"
```

In another terminal, pass that path to `./pulsar --socket PATH`. To test the exporter, run `go run ./cmd/exporter --socket PATH | ./pulsar --stdin`. Replace PATH with the printed path. Only the owner can open this socket. Close viewers with **q** and stop the collector with Ctrl+C. A hard crash may leave a socket file behind. Choose a new private directory on the next run. The collector refuses to overwrite an existing socket.

## Reading the display

- Linux CPU is the busy fraction across all CPUs. Memory in use is total minus available. Disk usage is for the root filesystem. Host transfer rates use devices with a physical device entry in sysfs. Virtual-only interfaces may have no readings.
- Docker CPU uses 100% per logical core. Memory uses the Engine's reported usage including cache. Project CPU and memory sum running instances. An unavailable component makes the corresponding sum unknown. A project with stopped containers shows CHECK. This is a process-state indicator only.
- Docker network and block I/O rates come from cumulative counters. The current version polls the inventory and running container stats. It does not deduplicate shared network namespaces or collect per-volume storage usage. Avoid using these totals for accounting.
- The collector targets one snapshot every 2.5 seconds while subscribed or using stdout. It polls up to four running containers concurrently with a three-second deadline for the Docker sample. Missing readings appear as `--`. An inaccessible Engine or an inventory over 512 containers makes Docker unavailable. Graphs show up to 30 samples, with fixed scales for percentages.
- The local protocol carries complete newline-delimited JSON snapshots under 1 MiB. Version 1 uses `ok`, `unsupported`, `disabled`, and the empty state for unknown. Each stream has one host and generation, increasing sequence numbers, and UTC timestamps. A gap increments the missed count. A timestamp more than ten seconds from the local clock is stale.
- A slow viewer may skip snapshots. There is no durable history or recovery of missed samples in this prototype. The SSH and installation documents describe future work.

## Development checks

```sh
go test -race ./...
go vet ./...
```
