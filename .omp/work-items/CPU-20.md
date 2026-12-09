# CPU-20: Multiple CPU types

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** PLT-04, CPU-14, CPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

An Intel part with performance and efficiency cores cannot be described by one frame. CPU-X creates one metaframe per core type, names them `#0 performance` and `#1 efficiency`, and lets the reader switch. This item adds hybrid detection and the per-type split, which is the last CPU item because it touches every other one.

## How to do it

1. Extend `Topology` with `Types []CoreType{ Purpose, Cores, Threads, FirstCPU }`, detected on Linux from `/sys/devices/system/cpu/cpuN/topology/core_type` on 5.16 and later, and on Intel from CPUID leaf `0x1A` on older kernels.
2. On Windows, group `GetLogicalProcessorInformationEx` entries by `EfficiencyClass`, highest class first, matching the P-core then E-core order CPU-X uses.
3. On AMD, and on any single-type machine, emit one type with purpose `general`, matching libcpuid’s `PURPOSE_GENERAL`.
4. Name frames with `format.CPUTypeName(index, purpose)` producing `#0 performance`, `#1 efficiency`, `#2 low-power efficiency`, and `#0 general`.
5. Make the selected type affect frequency, temperature, and cache reads, since each may differ per type. This is the coupling that makes the item late rather than early.

## Verification

- Hybrid fixture: two efficiency classes, asserting two frames, their names, and their core counts.
- Single-type fixture asserting exactly one frame with the `general` purpose, so non-hybrid machines do not gain an empty second frame.
- Selected-type test: `--type 1` changes the core count and the frequency source, proven with distinct fixtures.
- On a real hybrid laptop, compare frame count and names against `cpu-x --dump`.
