# SYS-05: Swap used and total

**Section:** System tab · **Milestone:** M1 · **Status:** done
**Depends on:** SYS-04 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

One row, `used / total`, hidden entirely when there is no swap. The hiding matters because a `0.00 GiB / 0.00 GiB` row reads as a bug rather than as a configuration.

## How to do it

1. Read `SwapTotal` and `SwapFree` from `/proc/meminfo` and compute used.
2. Skip the row when `SwapTotal` is zero, matching CPU-X, which only sets the label when the total is positive.
3. On Windows, read the page file through `Win32_PageFileUsage` or the `ullTotalPageFile` field of `GlobalMemoryStatusEx`, and subtract the physical total to approximate swap.
4. Format with the swap prefix chosen independently of the memory prefix, because swap totals differ from memory totals by orders of magnitude on small machines.

## Verification

- A fixture with zero swap asserts the row is absent, not zero-valued.
- A fixture with 2 GiB of swap asserts the used-over-total string.
- A live cross-check against `free -b` swap line.
