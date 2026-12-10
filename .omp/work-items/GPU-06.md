# GPU-06: Device ID

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The `vendor:device` pair, `0x10DE:0x2484`, which is the identity a reader pastes into a driver search. Small field, but it is the one that disambiguates two cards with similar marketing names.

## How to do it

1. Format the two 16-bit IDs from PCI as `0x%04X:0x%04X`, matching CPU-X’s device-id string.
2. On Windows, parse `PNPDeviceID` for the `VEN_` and `DEV_` segments and format identically, so a reader can compare a Linux dump with a Windows dump.
3. Keep the subsystem ID out of this row. CPU-Z reports it separately, and mixing them makes the value non-canonical.

Implemented as `0x%04X:0x%04X` from the PCI ids on both OSes; the Windows registry view already yields the same vendor and device ids, so no `PNPDeviceID` parsing was needed.

## Verification

- A fixture with a known card asserts the exact string.
- A Windows fixture with a `PNPDeviceID` asserts the same string the Linux side produces for the same device.
