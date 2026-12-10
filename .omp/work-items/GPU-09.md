# GPU-09: Temperature, usage, voltage, and power

**Section:** Graphics tab · **Milestone:** M7 · **Status:** open
**Depends on:** PLT-05, GPU-01, GPU-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Four live rows, and the hardest item in the tab because every driver exposes a different subset through a different source. CPU-X switches on the driver enum and fills what it can, then reports a failure only when every row failed.

## How to do it

1. Consume `gpu.Adapter.Driver` and `DriverKind` from `pkg/gpu` rather than detecting the driver again; the enum already covers amdgpu, radeon, i915, xe, nouveau, and nvidia.
2. Build a per-driver reader table, mirroring `src/core/libpci.cpp`: `amdgpu` reads hwmon `temp1_input`, `gpu_busy_percent`, `in0_input`, and `power1_input`; `radeon` reads hwmon temperature and `radeon_pm_info` for voltage; `nvidia` shells out to `nvidia-smi`; `nouveau` reads hwmon temperature and `pstate`.
3. Apply the divisors exactly: millidegrees for temperature, microvolts for voltage, microwatts for power, and percent as-is for usage. A divisor mistake produces a plausible wrong number, so each one gets a test.
4. Match the GPU tool output by PCI bus ID, so a two-card machine reports each card’s own values.
5. Mark a row `StateUnknown` when its source file is absent, and log once per card rather than once per refresh, which is what CPU-X’s `init_done` flag does.
6. On Windows, use NVAPI or the vendor SDK for NVIDIA, and vendor APIs otherwise; there is no generic WMI source. Report unavailable per row when no SDK is linked.

## Verification

- The CPU-X sample set: captured `nvidia-smi`, `radeon_pm_info`, `pp_dpm_sclk`, and nouveau `pstate` output, each asserting the parsed value after the divisor.
- A hwmon fixture with temperature and voltage files asserts both rows.
- A fixture where only temperature exists asserts one row filled and three unknown, with no error.
- Live comparison against `sensors`, `nvidia-smi`, and `cpu-x --dump` on the same host.
