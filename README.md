# whatchamacallit

The stupid system monitoring tool. Displays basic system information from the command line.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26 or later

## Build

```bash
go build -o bin/whatchamacallit .
```

## Install

```bash
./scripts/install.sh
```

Remove everything with:

```bash
./scripts/install.sh --uninstall
```

## Usage

```bash
# Display system information
whatchamacallit system info

# Print the data model as a tree, as JSON, or as a static HTML page
whatchamacallit report --dump
whatchamacallit report --json
whatchamacallit report --html report.html

# Browse the data in a full screen text interface
whatchamacallit tui
```

Example output (Linux):

```text
╭─ System: Operating System ─────────────────────────╮
│  Name      Fedora Linux 45 (Workstation Edition)   │
│  Kernel    Linux 7.3.4-300.fc45.x86_64             │
│  Hostname  OFFICE-PC                               │
│  Uptime    0 days, 1 hours, 12 minutes, 6 seconds  │
╰────────────────────────────────────────────────────╯

╭─ System: Memory ─────────────────╮
│  Used     11.19 GiB / 15.48 GiB  │
│  Buffers   0.00 GiB / 15.48 GiB  │
│  Cached    4.67 GiB / 15.48 GiB  │
│  Free      0.27 GiB / 15.48 GiB  │
│  Swap     4.06 GiB / 8.00 GiB    │
╰──────────────────────────────────╯

╭─ System: Firmware ─────────╮
│  UEFI Boot            yes  │
│  Secure Boot          no   │
│  HVCI (Windows Only)  no   │
╰────────────────────────────╯

╭─ User ───────────────────────╮
│  Username        user        │
│  Display Name    user        │
│  User ID (UID)   1000        │
│  Group ID (GID)  1000        │
│  Home Directory  /home/user  │
╰──────────────────────────────╯

╭─ About ───────────────────────────────────────────────╮
│  Version  v0.1.0-dev                                  │
│  Author   Muhammad Refansa Ali Muzky                  │
│  Site     https://github.com/refansa/whatchamacallit  │
╰───────────────────────────────────────────────────────╯

╭─ About: License ─────────────────────────────────────────────────╮
│  Copyright  Copyright (c) 2026 Muhammad Refansa Ali Muzky        │
│  License    This software is distributed under the terms of MIT  │
│  Warranty   This program comes with ABSOLUTELY NO WARRANTY       │
╰──────────────────────────────────────────────────────────────────╯
```

## Configuration

Whatchamacallit reads an optional JSON file and environment variables. See [Configuration](docs/configuration.md) for the paths, keys, and precedence order.

## Development

```bash
go build ./... # verify whether the whole codebase compiles
go test ./...  # run all tests
task lint      # run lint check
task fmt       # run lint format
```

## License

[MIT](LICENSE) © 2026 Muhammad Refansa Ali Muzky
