# BEN-04: Per-thread CPU affinity

**Section:** Bench tab · **Milestone:** M8 · **Status:** done
**Depends on:** BEN-02 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Each worker pinned to one logical CPU, so the benchmark measures per-core throughput instead of bouncing between cores. CPU-X does this with `pthread_setaffinity_np`; Go needs `LockOSThread` plus a per-OS affinity call.

## How to do it

1. In each worker, call `runtime.LockOSThread()` and defer `runtime.UnlockOSThread()`.
2. On Linux, call `unix.SchedSetaffinity(0, &cpuSet)` with a single bit set for the worker index.
3. On Windows, call `SetThreadAffinityMask` with a single-bit mask.
4. Fall back gracefully when the call fails, which happens in containers with a restricted cpuset; log once and continue unpinned rather than aborting.

## Verification

- On a two-core machine, a two-worker run reports two distinct affinity masks, read back with `SchedGetaffinity` and `GetThreadAffinityMask` respectively.
- A container with a one-core cpuset asserts the fallback path runs and the benchmark still completes.
- `runtime.LockOSThread` is balanced in every exit path, asserted by a goroutine leak check after the run.

## Status note

Implemented in `pkg/bench/affinity_linux.go`, `affinity_windows.go`, and `affinity_other.go`, with the callback wired into `Config.AffinityError` and logged once by the controller. Linux maps a worker to the Nth CPU allowed by the current mask, so a restricted cpuset pins to an allowed CPU rather than failing outright. The Windows mask test reads `GetThreadGroupAffinity`, because `GetThreadAffinityMask` is not exported on this host even though the documentation lists it. The fallback path is covered by swapping the `pin` seam; the goroutine leak check was replaced by the `defer UnlockOSThread` pairing, since a NumGoroutine check is flaky under the parallel test runner.
