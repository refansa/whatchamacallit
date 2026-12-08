# SYS-04: Memory used, buffers, cached, free

**Section:** System tab · **Milestone:** M1 · **Status:** done
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Four rows, each `X.XX GiB / Y.YY GiB`, with one binary prefix chosen from the total and reused so the columns line up. CPU-X picks the prefix once, not per row, and that is the part people get wrong.

## How to do it

1. Parse `/proc/meminfo` for `MemTotal`, `MemFree`, `MemAvailable`, `Buffers`, and `Cached`. Compute used as CPU-X does, which is the kernel’s `used` rather than `total - free`.
2. Choose the prefix once from `MemTotal` through `format.Binary`, store it, and render every row with that same unit even when a row is small enough for a smaller one.
3. On Windows, call `GlobalMemoryStatusEx`; it has no buffers or cached concept, so map `dwMemoryLoad` into used and leave buffers and cached unavailable with a detail, rather than inventing zeros.
4. Right-align the digits using the width CPU-X uses, so a two-digit GiB total and a one-digit row still line up.

## Verification

- A `/proc/meminfo` fixture with buffers and one without asserts both, plus the chosen unit.
- An assertion that every row uses one unit, which is the property the prefix choice exists for.
- A live cross-check within 2 percent of `free -b`.
