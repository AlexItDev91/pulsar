# Pulsar

Pulsar is a terminal monitor for Linux servers and Docker containers. The design pairs a read-only SSH client for macOS, Windows, and Linux with a Linux agent that watches services and collects metrics even when every terminal is closed.

**Project status — design phase.** This repository currently contains documentation only. The commands, screens, and installation procedures describe the planned first release.

## How it will work

1. An administrator installs the server components with one command in a Linux terminal or through Ansible.
2. An operator registers a public key for read-only access and verifies the server’s identity through a trusted channel.
3. The operator runs `pulsar`, selects a server, and opens the overview. From there, they can inspect a project, container, or background task.
4. When the client exits, the agent continues collecting metrics and sending alerts. A separate local policy controls automatic recovery.

## Documentation

- [Architecture, permissions, and development roadmap](docs/roadmap.md)
- [Terminal layout, metrics, data delivery, and resource budget](docs/monitoring.md)
- [First connection, multiple servers, and SSH access](docs/access.md)
- [Builds, one-command installation, upgrades, and rollback](docs/installation.md)

[MIT license](LICENSE)
