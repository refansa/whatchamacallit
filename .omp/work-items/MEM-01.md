# MEM-01: Per-stick manufacturer and DIMM frames

**Section:** Memory tab · **Milestone:** M5 · **Status:** done
**Depends on:** PLT-04, MB-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The Memory tab builds one frame per occupied DIMM. This item adds the frame construction and the first field, manufacturer, from SMBIOS Type 17. It also decides which slots count as occupied, because an empty slot must not produce an empty frame.

## How to do it

1. Add `pkg/dmi/memory.go` decoding Type 17: locator at 0x10, bank locator at 0x11, size at 0x0C, type at 0x12, and the speed fields at the offsets that depend on the SMBIOS version.
2. Treat a device as occupied when its size field is non-zero and not `0xFFFF`; skip devices reporting `No Module Installed`.
3. Add Manufacturer from the Type 17 string index, trimmed. Fall back to a per-DIMM sysfs file only where one exists, which is rare.
4. On Windows, enumerate `Win32_PhysicalMemory`, read `Manufacturer`, `DeviceLocator`, and `Capacity`, and skip zero-capacity entries.
5. Build frames through `model.DIMMFrame` so the `Stick 1` labels match CPU-X.

6. Add `cmd/memory/memory.go` with a `memory` Cobra command that runs the collectors backing the Memory tab and renders only that tab through the table renderer.

## Verification

- A DMI fixture with two occupied and two empty slots asserts exactly two frames.
- A fixture where every slot is empty asserts the Memory tab is hidden, matching CPU-X’s page-visibility rule.
- Live comparison against `dmidecode -t 17` and `Get-CimInstance Win32_PhysicalMemory`.
- `go run . memory` renders only the Memory tab.
