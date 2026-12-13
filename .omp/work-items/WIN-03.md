# WIN-03: Monotonic cache clock on non-Linux

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** CAC-03 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

`pkg/cache/affinity_other.go:33` returns the wall clock in nanoseconds. On Windows the wall clock ticks at about 15.6 ms, so a short cache run measures zero elapsed time and `throughput` returns 0. Three consecutive runs of `TestMeasureShortWorkingSet` reported `0.000000`, and `TestMeasureDirection` reported L1 at `0.000000` against L3 at 69 to 241 MB/s.

## How to do it

1. Replace the absolute timestamp with a monotonic base: keep a package-level `epoch = time.Now()` and return `time.Since(epoch)`, which uses the monotonic reading on Windows. Do not change the `time.Duration` signature.
2. Leave the Linux `CLOCK_THREAD_CPUTIME_ID` implementation alone.
3. Add a test that a busy loop of at least one millisecond reports a positive duration and a positive throughput on every platform.
4. Re-run the direction, stability, and short-working-set tests three times on Windows.

Implemented: Windows reads `QueryPerformanceCounter` in `pkg/cache/affinity_windows.go` because `time.Now` on this host advances in roughly 50 µs steps and short runs measured zero. The `!linux && !windows` file keeps the monotonic `time.Since` base, and Linux keeps `CLOCK_THREAD_CPUTIME_ID`. The choice is recorded in [the cache deviations](../deviations/cache.md).

## Verification

- `go test ./pkg/cache -count=3` passes on Windows and on Linux.
- `TestMeasureShortWorkingSet` reports a speed above zero.
- Five consecutive `go run . caches` runs print no `0.0 MB/s`.
- Linux speeds stay within the existing noise band.
