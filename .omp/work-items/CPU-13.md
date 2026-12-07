# CPU-13: Cache labels on the CPU tab

**Section:** CPU tab · **Milestone:** M3 · **Status:** open
**Depends on:** CAC-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The CPU tab shows four short cache lines, `8 x 32 KB, 8-way`, which are the same data the Caches tab shows in detail. This item renders the shared parse with a compact formatter rather than reading hardware again, so the two tabs can never disagree.

## How to do it

1. Add `format.CacheShort(instances, sizeKB, assoc int) string` producing `%d x %d KB, %d-way` for instances greater than one and `%d KB, %d-way` otherwise, matching CPU-X’s `format_cache_level`.
2. Consume `cachemodel.Level` values from `CAC-01`. Do not open CPUID here; the parse happens once.
3. L3 and L4 sizes are reported in MB by CPU-X while L1 and L2 are in KB, so the formatter takes a unit argument and the caller decides.
4. Render the rows only when the level reports a non-zero size, so a CPU with no L3 shows three rows rather than a `0 KB` row.

## Verification

- Formatter test with instances 1, 2, and 8, and with associativity 2, 8, and 16.
- Integration test asserting the CPU tab cache strings and the Caches tab detail strings derive from the same `Level` values for a fixture, so a divergence fails.
- Fixture with no L3 asserts the row is absent.
- Compare the four rows against `cpu-x --dump` on a host with a known cache topology.
