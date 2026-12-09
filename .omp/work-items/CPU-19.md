# CPU-19: Bus Speed label

**Section:** CPU tab · **Milestone:** M3 · **Status:** done
**Depends on:** PLT-09, PLT-05 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The base clock, usually 100 MHz but sometimes 99.8 on a spread-spectrum board. CPU-X takes it from dmidecode’s External Clock, then an MSR, then allows an override from the environment. The multiplier row and the cache benchmark both depend on it, so a wrong value corrupts several rows.

## How to do it

1. Add `pkg/cpufreq/bus.go` with a three-source chain: SMBIOS Type 4 `External Clock`, then MSR `0xCE` when privileged, then the configuration override.
2. Format `%.2f MHz` through the shared helper, keeping two decimals because the interesting values are near 100.00.
3. Honour the override from PLT-09 unconditionally, including over a firmware value, because CPU-X’s `CPUX_BCLK` is a debugging tool that must win.
4. On Windows, derive from `Win32_Processor.CurrentClockSpeed` divided by the max ratio, and document that it is derived rather than read.

## Verification

- Fixture per source, asserting precedence order: override beats MSR beats SMBIOS.
- Override test with `WHA_BCLK=100.0` asserting both the bus row and the multiplier row change consistently.
- A machine whose SMBIOS clock is absent asserts the MSR path is used.
- Compare against `cpu-x --dump` with the same override, which is the cleanest way to isolate this row.

## Status note

The Windows source is SMBIOS Type 4 `External Clock` through `pkg/dmi`, which is readable on both targets. The `Win32_Processor` derivation is not used because it would add a second WMI query for the same value.
