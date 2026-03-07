# Copilot Instructions

## Project Overview

`whatchamacallit` is a cross-platform CLI system monitoring tool built in Go. It exposes system information (OS, hostname, user, firmware) via a `whatchamacallit system info` command. The module path is `github.com/refansa/whatchamacallit`.

## Build & Run

```bash
make build        # Outputs binary to bin/whatchamacallit
make run          # go run .
go build ./...    # Verify the whole codebase compiles
```

## Tests

```bash
go test ./...                                           # Run all tests
go test -run TestFunctionName ./pkg/sysinfo/            # Run a single test in a package
go test -run TestRightPad ./pkg/strings/                # Example: run padding tests
```

## License Headers

Every `.go` file must begin with the MIT license header. Use `make addlicense` to apply it automatically, or `make addlicense-check` to verify.

```bash
make addlicense        # Apply license headers
make addlicense-check  # Check all files have headers
```

## Architecture

```
main.go → cmd.Execute()
            └── cmd/ (Cobra commands)
                 ├── root.go          (root command, version)
                 └── system/
                      ├── system.go   (system subcommand group)
                      └── info/
                           └── info.go  (calls pkg/sysinfo, formats output)

pkg/sysinfo/             (core system information retrieval)
    sysinfo.go           (GetSystemInfo — cross-platform entry point)
    userinfo.go          (user info via os/user)
    windows_version.go   (Windows OS version via kernel32/ntdll syscalls)
    windows_uefi.go      (Windows UEFI detection)
    linux_version.go     (Linux OS version from /etc/os-release)
    linux_uefi.go        (Linux UEFI detection from /sys/firmware/efi)

internal/version/        (version constant, currently v0.1.0-dev)
pkg/strings/padding.go   (RightPad/LeftPad helpers for aligned CLI output)
```

## Platform-Specific Code

Cross-platform logic is split using Go build tags. Each platform pair (Windows/Linux) has its own source file:

```go
//go:build windows
```

When adding new platform-specific functionality, create `feature_windows.go` and `feature_linux.go` files with the appropriate build tags. Do not use `runtime.GOOS` checks at runtime.

## Key Conventions

- **CLI framework:** [Cobra](https://github.com/spf13/cobra). New commands follow the existing pattern in `cmd/system/`.
- **Output formatting:** Use `pkg/strings` `RightPad`/`LeftPad` for aligned terminal output; `RightPad`/`LeftPad` panic on negative lengths.
- **Error handling:** Current code uses `panic(err)` in command handlers — maintain consistency until a proper error-handling strategy is adopted.
- **Exported symbols:** All public types and functions in `pkg/` must have doc comments.
