# CPU-06: Specification (brand string) label

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** PLT-03, CPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The specification row is the full marketing string, `AMD Ryzen 9 7950X3D 16-Core Processor`. It looks trivial and is not: firmware pads it with trailing spaces, sometimes with NULs, and the AMD multi-leaf brand string needs three leaves concatenated in order.

## How to do it

1. Read the brand string from CPUID leaves `0x80000002` through `0x80000004` on x86, concatenating the four 32-bit registers per leaf in little-endian byte order. Use a dedicated function in `pkg/cpuid/brand.go` so the byte order is tested once.
2. Trim trailing spaces and NUL bytes. CPU-X calls `string_trim`; the effect is `strings.TrimSpace` plus trimming `\x00`.
3. On Windows, prefer registry `ProcessorNameString`, which is the same string the OS shows and avoids the multi-leaf assembly. On Linux, prefer `/proc/cpuinfo` `model name` for the same reason, and keep the CPUID path as the fallback for a stripped-down procfs.
4. Normalise internal runs of whitespace to one space, because some firmware inserts double spaces that survive trimming.
5. Keep the raw value available in `Detail` so a mismatch with CPU-X can be diffed without re-reading hardware.

## Verification

- Fixture per vendor: Intel with a padded string, AMD with the three-leaf split, one with NUL padding, one with double spaces.
- Exact string equality against `cpu-x --dump` on the same host; trim differences are the most common drift here.
- A test asserting the CPUID path and the procfs path agree on the same machine, which catches a byte-order bug in the leaf assembly.
