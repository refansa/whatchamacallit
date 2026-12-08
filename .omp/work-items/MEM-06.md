# MEM-06: Rank

**Section:** Memory tab · **Milestone:** M5 · **Status:** done
**Depends on:** MEM-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The module rank count, `2` for dual-rank, which readers care about for performance. It lives in the attributes byte of Type 17 and is absent from older SMBIOS layouts.

## How to do it

1. Decode attributes bits 4-7 as `rank - 1` when the SMBIOS version includes the field.
2. For older layouts, infer from the `Total Width` and `Data Width` pair where the arithmetic is unambiguous, and leave empty otherwise.
3. On Windows, `Win32_PhysicalMemory` exposes `Rank` directly on recent versions and the same attributes encoding otherwise; prefer `Rank`.
4. Render a bare number, as CPU-X does.

## Verification

- A fixture with a known rank asserts the number; an older layout asserts an empty row rather than a wrong one.
- Live comparison against `dmidecode -t 17` rank line.
