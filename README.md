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
