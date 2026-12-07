# MEM-05: Size

**Section:** Memory tab · **Milestone:** M5 · **Status:** open
**Depends on:** MEM-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The module capacity with a unit, `16384 MBytes` in CPU-X. SMBIOS encodes it in MB for small modules and switches to an extended field for large ones, which is the trap.

## How to do it

1. Decode the size field: below 0x7FFF the value is MB; 0x7FFF means the extended size field is authoritative and is also in MB; 0xFFFF means unknown.
2. Format through `format.Binary` with the unit choice CPU-X makes, so `16384 MBytes` on both OSes.
3. Skip the frame entirely on an unknown size when the slot is otherwise occupied, and log the slot, because an occupied unusable slot is a firmware bug worth seeing.

## Verification

- A fixture with 0x7FFF plus an extended size asserts the extended value is used.
- A fixture with 0xFFFF asserts the frame is skipped and a log line appears.
- The sum of module sizes equals the System tab memory total within rounding.
