# CAC-01: Cache descriptors, owning the CPUID parse

**Section:** Caches tab · **Milestone:** M3 · **Status:** done
**Depends on:** CPU-07 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Every cache figure in the tool, on both tabs, comes from one parse of the CPUID cache leaves. This item owns that parse and exposes per-level descriptors: size, instance count, associativity, and line size for L1 data, L1 instruction, L2, and L3. The CPU tab renders four compact rows from it and the Caches tab renders the detail, which is why the parse has to live in a package both tabs import rather than in either tab.

## How to do it

1. Add `pkg/cache/cache.go` with `type Level struct { Depth int; Kind Kind; SizeKB, Instances, Assoc, LineSize int }` and `Parse(leaves LeafSource) ([]Level, error)`.
2. Read the deterministic-cache leaf `0x04` on Intel, iterating subleafs from 0 until the cache type is zero, decoding EAX bits for type, level, line size, and partitions, EBX for ways, sets, and shared threads, and ECX for size in sets times ways times line size.
3. Read `0x80000005` and `0x80000006` on AMD for L1 and L2, and `0x8000001D` for the deterministic view where present. Prefer `0x8000001D` when available and fall back to the legacy leaves, which is the order CPU-X effectively gets from libcpuid.
4. Cross-check on Linux against `/sys/devices/system/cpu/cpu0/cache/index*/` `size`, `coherency_line_size`, `ways_of_associativity`, and `shared_cpu_list`. Where they disagree, prefer CPUID for the descriptor and log the sysfs value, because sysfs reflects what the kernel thinks and can be stale after a microcode update.
5. On Windows, call `GetLogicalProcessorInformationEx` with `RelationCache` and map `CACHE_DESCRIPTOR` fields, which give size, associativity, and line size directly.
6. Verify the instance count arithmetic: `Instances` is derived from `shared_cpu_list` on Linux and from `CACHE_FULLY_ASSOCIATIVE` plus the processor mask on Windows, and CPU-X’s `format_cache_level` multiplies by it.

7. Add `cmd/caches/caches.go` with a `caches` Cobra command that runs the collectors backing the Caches tab and renders only that tab through the table renderer.

## Verification

- CPUID fixture with L1D, L1I, L2, and L3 exercises every decoding branch and asserts the four descriptors.
- A CPUID fixture with a zero first subleaf asserts an empty slice and no error, which is the no-cache-information case.
- A cross-check test that runs the CPUID parse and the sysfs parse on the live machine and asserts the level count matches; mismatched count is the signal that the decode offset is wrong.
- Windows test over a captured `RelationCache` buffer with an SMT-aware shared mask.
- Integration: the CPU tab cache rows and the Caches tab detail rows come from the same slice, asserted by comparing values through the model. This assertion lands with CPU-13, the consumer of this parse; CAC-01 is complete without it.
- `go run . caches` renders only the Caches tab.
