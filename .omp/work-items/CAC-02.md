# CAC-02: L4 cache row

**Section:** Caches tab · **Milestone:** M3 · **Status:** done
**Depends on:** CAC-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

L4 exists on a handful of parts, mostly Intel Broadwell with eDRAM and a few server chips, and the CPU tab has no row for it. This item adds the Caches tab row and keeps the CPU tab unchanged, matching CPU-X, which only builds an L4 frame in the Caches tab.

## How to do it

1. Decode the L4 entry from the same deterministic leaf by accepting cache level 4 in the parse, so `CAC-01` produces it without a second reader. If the parse currently stops at level 3, this is where it stops truncating.
2. Add the frame only when a level-4 entry exists. The Caches tab builds one frame per discovered level, so this is a matter of not filtering.
3. Format the size in MB, matching CPU-X’s `l4_cache >> 10` with an MB unit, while L1 and L2 stay in KB.
4. Add the speed row alongside, which the benchmark item fills for whatever levels exist.

## Verification

- Fixture with an L4 entry asserts the row appears with the MB unit.
- Fixture without L4 asserts the Caches tab has exactly three levels, not a zero-valued fourth.
- Unit test that an L4 with a size smaller than 1 MB still renders in MB with a fractional value rather than rounding to zero.
- On hardware without L4, the tab and the dump agree on three cache frames.
