# GPU-11: Memory used

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

VRAM in use over total, `??? / 8192 MiB` when the used half is unknown, which is CPU-X’s honest placeholder. This row is the one that tells a reader whether a workload fits.

## How to do it

1. On `amdgpu`, read `mem_info_vram_used` and `mem_info_vram_total` and divide by 1 MiB.
2. On Windows, call `IDXGIAdapter3::QueryVideoMemoryInfo` for the current and budget values.
3. Format `%.0f MiB / %.0f MiB` through the shared binary formatter.
4. When only the total is known, render `??? / total`, matching CPU-X’s literal, rather than an empty row, because the total is still useful.

Implemented from `mem_info_vram_used` and `mem_info_vram_total`, rendering `??? / total MiB` when only the total is known. Windows renders `StateUnavailable` because DXGI is not linked.

## Verification

- A sysfs fixture with both files asserts the pair; one with only the total asserts the `???` form.
- Live comparison against `cat /sys/class/drm/card0/device/mem_info_vram_used`.
