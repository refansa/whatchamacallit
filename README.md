# whatchamacallit

The stupid system monitoring tool. Displays basic system information from the command line.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26 or later

## Build

```bash
make build        # outputs binary to bin/whatchamacallit
# or
go build -o bin/whatchamacallit .
```

## Usage

```bash
# Display system information
whatchamacallit system info
```

Example output (Linux):

```text
╭─ System ──────────────────────────────────────╮
│  Operating System Platform  linux             │
│  Operating System Version   Ubuntu 24.04 LTS  │
│  Machine Hostname           mymachine         │
│  UEFI Boot                  yes               │
│  Secure Boot                no                │
│  HVCI (Windows Only)        no                │
╰───────────────────────────────────────────────╯

╭─ User ───────────────────────╮
│  Username        jdoe        │
│  Display Name    John Doe    │
│  User ID (UID)   1000        │
│  Group ID (GID)  1000        │
│  Home Directory  /home/jdoe  │
╰──────────────────────────────╯
```

Boolean fields render as `yes` / `no`, coloured green and red.

## Development

```bash
make run              # run without building
go build ./...        # verify the whole codebase compiles
go test ./...         # run all tests
```

## License

[MIT](LICENSE) © 2026 Muhammad Refansa Ali Muzky
