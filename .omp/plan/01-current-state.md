# Current state of whatchamacallit

`whatchamacallit` is a Go CLI that prints eleven fields: six system facts and five user facts. Everything else in this plan is absent. This page fixes the baseline so later diffs are measurable, not remembered.

## Surface

The binary exposes exactly one leaf command:

```text
whatchamacallit system info
```

Cobra wires three files: `cmd/root.go` (`rootCmd`, version flag), `cmd/system/system.go` (`SystemCmd` group), and `cmd/system/info/info.go` (`InfoCmd`, `RunE`). No other subcommand exists. There are no flags, no arguments, no config file, no environment variables, and no persistent state.

Output is a fixed two-section table through `internal/render`:

| Section | Rows |
| --- | --- |
| System | Operating System Platform, Operating System Version, Machine Hostname, UEFI Boot, Secure Boot, HVCI (Windows Only) |
| User | Username, Display Name, User ID (UID), Group ID (GID), Home Directory |

`internal/render.Table` renders an ANSI-styled table when `NoColor` is false, and `yes`/`no` for flags when `NoColor` is true. `Row.Value` is a `model.Value`. `Print` writes to `os.Stdout`; `Fprint` takes an `io.Writer` and exists only because the tests need it.

## Data model

`pkg/sysinfo` holds the whole model:

```go
type SystemInfo struct {
	OSPlatform   string
	OSVersion    string
	Hostname     string
	UserInfo     UserInfo
	IsUEFIBoot   bool
	IsSecureBoot bool
	IsHVCI       bool
}

type UserInfo struct {
	UserName      string
	DisplayName   string
	UserID        string
	GroupID       string
	HomeDirectory string
}
```

`GetSystemInfo` calls five helpers in sequence and returns on the first error: `GetOSVersion`, `os.Hostname`, `GetUserInfo`, `IsUEFIBoot`, `IsSecureBoot`, `IsHVCI`. A failure in `os.Hostname` or `user.Current` aborts the whole command. No field degrades independently.

## Per-platform sources

Both platforms implement the same five functions behind build tags. There are no fallbacks and no privileged reads.

| Function | Linux | Windows |
| --- | --- | --- |
| `GetOSVersion` | `PRETTY_NAME` from `/etc/os-release`, parsed by `parseOSRelease`; literal `Linux (Unknown Distro)` when the file is missing | `ntdll!RtlGetVersion` through a hand-rolled `OSVERSIONINFOEXW`, mapped to `Windows 10` or `Windows 11` by build number |
| `IsUEFIBoot` | `os.Stat("/sys/firmware/efi")` | `kernel32!GetFirmwareType` |
| `IsSecureBoot` | read `/sys/firmware/efi/efivars/SecureBoot-8be4df61-…`, byte 4 equals 1 | registry `HKLM\SYSTEM\CurrentControlSet\Control\SecureBoot\State\UEFISecureBootEnabled` |
| `IsHVCI` | constant `false` | registry `…\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity\Enabled` |
| `GetUserInfo` | `os/user` with no post-processing | `os/user`, then strip the `HOSTNAME\` prefix |

The Windows registry helper `readRegistryDWORD` uses `syscall.RegOpenKeyEx` and `syscall.RegQueryValueEx`. Nothing else touches the registry, WMI, or any Windows API.

## Tests

Four test files exist, all unit-level and all fixture-free:

- `internal/render/table_test.go`: the same seven rendering cases plus the model mapping and the three value states.
- `pkg/strings/padding_test.go`: `LeftPad` and `RightPad` table tests plus negative-length panic cases.
- `pkg/sysinfo/osrelease_parser_test.go`: seven `PRETTY_NAME` parsing cases.
- `pkg/sysinfo/secureboot_parser_test.go`: six EFI variable length and value cases.

No test reads real hardware, and no test exercises a command. There is no golden-output test, no table-driven dump comparison, and no CI workflow that runs `go test`. `.github` contains only `dependabot.yml` for the devcontainer.

## Build and repo conventions

`Makefile` has four targets: `build`, `run`, `addlicense`, `addlicense-check`. `addlicense` stamps an MIT header on every `.go` file and the repo enforces that convention by review. `go.mod` pins Go 1.26 and depends on Cobra 1.10.2 only.

`.gitignore` already ignores `plan/`, so this directory never reaches a commit.

## What is structurally absent

Grouped by the layer CPU-X needs:

| Layer | Status |
| --- | --- |
| CPU identification (vendor, codename, family/model/stepping, cache topology, instruction sets) | absent |
| Cache topology and cache speed measurement | absent |
| Motherboard, BIOS, chipset | absent |
| DMI/SMBIOS | absent |
| PCI enumeration | absent |
| Memory modules, channels, timings, SPD | absent |
| GPU enumeration and monitoring | absent |
| Uptime, memory usage, swap | absent |
| Benchmark and stress test | absent |
| Privileged reads (daemon or equivalent) | absent |
| TUI, GUI | absent |
| Structured output (`--dump`, JSON, report file) | absent |
| Internationalization | absent |
| Multi-CPU-type and multi-socket handling | absent |
| Temperature and voltage | absent |
| `GOOS` coverage beyond linux and windows | absent; the package has no other build-tagged files, so any third `GOOS` fails to compile |
