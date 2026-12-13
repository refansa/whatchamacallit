# WIN-02: WMI fallback for board, BIOS, and DIMMs

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** MB-01, MEM-01, WMI-01 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

MEM-01 asked for `Win32_PhysicalMemory` on Windows, and the MB-01 verification asked for a live check against `Win32_BaseBoard`. Both were skipped: Windows reads SMBIOS only. When the firmware table is missing or unparseable, the Motherboard and Memory tabs have no second source. This item adds one.

## How to do it

1. Add `pkg/dmi/wmi_windows.go` with `BaseBoard`, `BIOS`, and `MemoryDevices` backed by `root\cimv2` queries. Reuse the COM pattern from `pkg/hwmon/wmi_windows.go` and lock the OS thread around COM initialization.
2. `Win32_BaseBoard`: Manufacturer, Product, Version.
3. `Win32_BIOS`: Manufacturer, SMBIOSBIOSVersion, ReleaseDate converted to the BIOS date format, and SMBIOSMajorVersion and SMBIOSMinorVersion for the version string.
4. `Win32_PhysicalMemory`: Manufacturer, PartNumber, DeviceLocator, BankLabel, Capacity in bytes converted to MB, Speed, ConfiguredClockSpeed, SMBIOSMemoryType, and FormFactor, mapped to `dmi.MemoryDevice`.
5. In `internal/collect/motherboard.go` and `internal/collect/memory.go`, use SMBIOS first and the WMI source only when the table is missing or the parse produced no structures. Put the source name in `Value.Detail`.
6. Keep the Linux path and the existing fixtures unchanged.

Implemented: `pkg/dmi/wmi_windows.go` queries `Win32_BaseBoard`, `Win32_BIOS`, and `Win32_PhysicalMemory` through COM and exposes `FallbackBoard`, `FallbackBIOS`, and `FallbackMemory`. `internal/collect` uses SMBIOS first and the fallback only when the table fails or yields no devices, and board and BIOS fallbacks run only when a field is blank. WMI enumeration returns `S_FALSE` after the last row, which go-ole reports as an error, so both this loop and `pkg/hwmon/wmi_windows.go` treat it as end of stream. Live tests are gated by `WMI_INTEGRATION=1`.

## Verification

- A Windows test injects a failing table reader and a fake WMI result and asserts the Board, BIOS, and DIMM rows.
- `go run . memory` on the captured host renders stick frames when SMBIOS is disabled.
- `go run . motherboard` renders board and BIOS rows from WMI.
- The Linux tests do not compile any WMI code and still pass.
