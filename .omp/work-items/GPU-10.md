# GPU-10: Core clock and memory clock

**Section:** Graphics tab · **Milestone:** M7 · **Status:** open
**Depends on:** GPU-09 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Two live clock rows. They share the per-driver table with the monitoring item but have their own traps, including the zero-value case CPU-X patched, where a driver reports `0` and the row should read unavailable rather than `0 MHz`.

## How to do it

1. On `amdgpu`, read hwmon `freq1_input` for core and `freq2_input` for memory, both in Hz, dividing by 1e6.
2. On NVIDIA, query `clocks.gr` and `clocks.mem` through `nvidia-smi`.
3. On `i915`, read `<drm>/gt_cur_freq_mhz` for core and leave memory unavailable.
4. Apply the zero guard: a parsed value of zero becomes `StateUnknown` rather than `0 MHz`, matching the fix CPU-X made for issue 301.
5. Format `%.0f MHz` through the shared helper.

## Verification

- Fixtures for each driver assert both clocks at the documented divisor.
- A fixture returning `0` asserts an empty row, which is the regression the guard exists for.
- Live comparison against `nvidia-smi --query-gpu=clocks.gr,clocks.mem` and against `cpu-x --dump`.
