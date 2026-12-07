# MEM-02: Part Number

**Section:** Memory tab · **Milestone:** M5 · **Status:** open
**Depends on:** MEM-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The module part number, `CMK32GX5M2D6000Z36`, is what a reader uses to buy a matching kit. Firmware occasionally pads it with spaces or NULs, and occasionally reports `Unknown`.

## How to do it

1. Read the Type 17 part number string index and trim spaces and NULs.
2. Decide the `Unknown` case explicitly. Match CPU-X and print it, rather than hiding it, so a reader can tell an unprogrammed module from a missing one.
3. On Windows, `Win32_PhysicalMemory.PartNumber` is zero-padded in some firmware, so trim NULs as well as spaces.

## Verification

- A fixture with a padded part number asserts the trimmed value.
- A fixture reporting `Unknown` asserts pass-through, matching CPU-X, with the decision recorded here.
- Live comparison against the Windows CIM value on the same machine, which is what catches a NUL-trim bug.
