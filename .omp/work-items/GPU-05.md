# GPU-05: Compute Unit count

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-13 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The count of execution units, labelled `CU`, `WGP`, or `EU` depending on the vendor and generation. It is the one number that tells a reader how much parallelism the card has, and it comes from OpenCL rather than from PCI.

## How to do it

1. Query `CL_DEVICE_MAX_COMPUTE_UNITS` through the OpenCL loader in a child process, matching the adapter by PCI bus ID from `CL_DEVICE_PCI_BUS_ID_NV`, `CL_DEVICE_TOPOLOGY_AMD`, or the generic PCI fields.
2. Label by vendor and generation: `CU` for AMD before gfx10, `WGP` from gfx10, `EU` for Intel, and `SM` for NVIDIA.
3. When OpenCL is absent, leave the row empty with the detail `OpenCL not available`, rather than guessing from a model table.
4. Cache the result per adapter, since the probe is expensive and the value does not change.

## Verification

- An OpenCL stub returning a fixed compute-unit count asserts the string and the suffix for each vendor path.
- A machine without OpenCL asserts an empty row and a clear detail.
- Live comparison against `clinfo` on the same host.
