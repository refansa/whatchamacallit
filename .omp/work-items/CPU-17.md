# CPU-17: Core Speed label

**Section:** CPU tab · **Milestone:** M3 · **Status:** done
**Depends on:** PLT-06, CPU-14 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The current clock of the selected core, in MHz, which is the field readers watch while overclocking. It changes every refresh, so it must be cheap. CPU-X reads libcpuid’s `cpu_clock()` and falls back to `scaling_cur_freq`.

## How to do it

1. Add `pkg/cpufreq/freq.go` with `Current(core int) (float64, error)` reading `/sys/devices/system/cpu/cpuN/cpufreq/scaling_cur_freq`, dividing by 1000, and formatting `%4i MHz`.
2. Respect the selected core from PLT-06: the path uses the core index, and the core index is validated against the topology.
3. Add the `vcgencmd measure_clock arm` fallback for Raspberry Pi, which has no `cpufreq` directory.
4. On Windows, read registry `~MHz` as a static value, then `CallNtPowerInformation(ProcessorInformation)` for a live per-processor value where available. Prefer the live one and mark the static one with its detail.
5. Cache the path lookup per core; the directory walk is the slow part, not the read.

## Verification

- Fixture test for the `cpufreq` path and for the `vcgencmd` output, asserting the MHz string.
- Selected-core test: `--core 1` reads the `cpu1` frequency file, proven by two fixtures with different values.
- Missing-file test asserts `StateUnknown` and no panic.
- Live check within 5 percent of `grep MHz /proc/cpuinfo` at the same instant, or of `cpupower frequency-info`.
