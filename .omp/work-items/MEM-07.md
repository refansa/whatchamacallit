# MEM-07: Speed composite

**Section:** Memory tab · **Milestone:** M5 · **Status:** done
**Depends on:** MEM-01, PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X prints speed as `3200 MT/s (configured) / 3200 MT/s (max)`, skipping whichever half firmware leaves blank. Two SMBIOS fields plus a composite formatter, and the skipping is what makes it correct on boards that report only one.

## How to do it

1. Read the configured speed and the maximum speed, both in MT/s, using the offsets that match the SMBIOS version.
2. Add `format.SpeedComposite(configured, maximum string) string`, joining present parts with ` / ` and tagging each `(configured)` or `(max)`.
3. On Windows, `ConfiguredClockSpeed` and `Speed` are the equivalents.
4. When both are present and equal, still render both, matching CPU-X rather than collapsing them.

## Verification

- Three fixtures: both present, only configured, neither.
- A formatter test asserting the exact CPU-X strings.
- Live comparison against `dmidecode -t 17` speed lines.
