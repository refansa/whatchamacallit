# CPU-14: Cores label

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** PLT-04 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The physical core count, which is not `runtime.NumCPU` on any SMT machine. CPU-X prints it beside the thread count at the bottom of the tab and uses it to decide the `HT` or `SMT` prefix. This item builds the topology reader both OSes need.

## How to do it

1. Add `pkg/topology/topology.go` with `type Topology struct { Threads int; Cores int; Sockets int; CoreOf []int; PackageOf []int }`.
2. On Linux, read `/sys/devices/system/cpu/cpuN/topology/core_id`, `physical_package_id`, and `thread_siblings_list`. Fall back to `/proc/cpuinfo` `cpu cores` times socket count.
3. On Windows, call `GetLogicalProcessorInformationEx` with `RelationProcessorCore` and count the structures, using `EfficiencyClass` for the hybrid item.
4. Expose a zero-value-safe API: when the topology read fails, `Cores` is zero and the renderer falls back to `runtime.NumCPU` with a warning, rather than printing zero.

## Verification

- Fixture test over two sysfs trees: a 2-core without SMT and a 16-core with SMT, asserting both counts.
- A test asserting `Cores <= Threads` for every fixture, which catches the classic swap.
- On a live SMT machine, compare against `nproc` and `lscpu` for threads and cores respectively.
- Windows test over a captured `GetLogicalProcessorInformationEx` buffer, one SMT and one non-SMT.
