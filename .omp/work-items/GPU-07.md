# GPU-07: VBIOS Version

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The graphics card firmware version. Useful when a reader is chasing a vendor fix, and available in three different places depending on driver and vendor.

## How to do it

1. On `amdgpu`, read `<drm>/device/vbios_version`, a plain string file.
2. On NVIDIA, query `nvidia-smi --query-gpu=vbios_version --format=csv,noheader,nounits` and match by `--id=` the PCI bus ID.
3. On Windows, read `Win32_VideoController.VideoBIOSVersion`, which is a version quad rather than a vendor string, so format it consistently.
4. When no source yields a value, leave the row empty; do not fabricate from the model table.

Implemented from the `vbios_version` file, then `nvidia-smi` CSV for NVIDIA cards, parsed by `parseVBIOS`. Windows has no source because the WMI route was declined in GPU-01, so the row is empty there.

## Verification

- A sysfs fixture with a `vbios_version` file, and a captured `nvidia-smi` CSV, both assert the string.
- A fixture where the file is absent asserts an empty row.
- Live comparison against the raw file and against `nvidia-smi --query-gpu=vbios_version`.
