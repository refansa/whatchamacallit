# CPU-15: Threads label

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** CPU-14 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The logical thread count. It looks like `runtime.NumCPU`, and it is, except in a container where the cgroup limit is lower than the host count, and except when a CPU is offline. CPU-X reports what the kernel exposes, and so should this item, with a documented choice for the container case.

## How to do it

1. Add `Topology.Threads` from the same reader as the cores item: `runtime.NumCPU` on both OSes, cross-checked against the sysfs cpu list on Linux and `RelationProcessorCore` flags on Windows.
2. Decide the cgroup question explicitly: report the host count, matching `runtime.NumCPU` and CPU-X, and note the choice in the help text. A reader who wants the cgroup limit has `nproc --all` versus `nproc`.
3. Expose `SMT() bool` as `Threads > Cores`, which the instructions item consumes.

## Verification

- Fixture test where threads equals cores asserts `SMT()` false.
- Live check that the value equals `nproc` on Linux and `$env:NUMBER_OF_PROCESSORS` on Windows.
- A container test, if one is available, asserting the host count is reported and the choice is documented.
