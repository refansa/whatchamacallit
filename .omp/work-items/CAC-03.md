# CAC-03: Cache speed measurement

**Section:** Caches tab · **Milestone:** M3 · **Status:** open
**Depends on:** CAC-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The Caches tab is the one place CPU-X measures rather than reads: it runs a memory-level parallelism benchmark per level and prints `MB/s` beside each cache. This item ports that idea to Go and runs it off the UI thread, because a blocking benchmark freezes the interface for seconds on a large L3.

## How to do it

1. Add `pkg/cache/bench.go` with `Measure(levels []Level, test Test) ([]float64, error)` returning MB/s per level.
2. Allocate a working set sized to each level, 2 to 4 times the level size so the level is the bottleneck rather than the prefetcher, and fill it so the pages are resident before timing.
3. Implement a pointer-chase loop for the latency-sensitive part and a sequential walk for bandwidth, so the two numbers differ meaningfully. CPU-X’s bandwidth tool does several width variants; start with the two that matter and leave the rest for the test selector.
4. Pin the measuring goroutine to one CPU with `runtime.LockOSThread` plus affinity, run a fixed number of iterations rather than a fixed duration, and take the median of three runs to reduce scheduler noise.
5. Run it in a goroutine owned by the command, never inline in the fill path, and expose progress so the UI can show `measuring` rather than a blank row.

## Verification

- Stability test: three runs over the same working set return values within 15 percent of each other on an idle machine, asserted with a tolerance rather than equality.
- Direction test: the L1 number is greater than the L3 number on any machine, which is the sanity property a wrong working-set size breaks.
- Scale test on a small working set finishes in under a second so the test suite stays under a second.
- A machine with fewer levels than expected returns a shorter slice, not a panic.
