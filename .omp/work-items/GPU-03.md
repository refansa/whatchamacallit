# GPU-03: Kernel Driver name

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Which kernel driver owns the adapter, `amdgpu`, `i915`, `nvidia`. It matters because the monitoring rows depend on the driver: the same card exposes different files under `radeon` and `amdgpu`. Windows has no equivalent concept, so the row is unavailable there.

## How to do it

1. Read the symlink at `<bus path>/driver` and take the base name, which is CPU-X’s approach.
2. Keep the name plus a driver enum, because the monitoring item switches on the enum and the display needs the string.
3. Map the driver name to the enum with the same table CPU-X uses, including the Bumblebee variants detected through `optirun --status` where present.
4. On Windows, return `StateUnavailable` with the detail `no kernel driver concept`; report the WDDM driver version in the user-mode driver row instead.

Implemented as the `driver` symlink target's base name plus a `Kind` table for amdgpu, radeon, i915, xe, nouveau, and nvidia. The Bumblebee variants through `optirun --status` are not implemented; `optirun` is not a dependency here. Windows renders `StateUnavailable`.

## Verification

- A sysfs fixture with `driver -> ../../bus/pci/drivers/amdgpu` asserts `amdgpu` and the enum value.
- An unknown driver name asserts the string is still shown and the enum is unknown, so monitoring degrades rather than falsifying.
- A Windows test asserts `StateUnavailable`.
