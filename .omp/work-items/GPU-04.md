# GPU-04: UMD Version

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-13 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The user-mode driver version, which is what a reader needs when asking whether a bug is fixed in the latest driver. On Linux it comes from the same loader probes as the API versions; on Windows it is a direct WMI field.

## How to do it

1. On Windows, read `Win32_VideoController.DriverVersion` and format it as the vendor does, since the raw string is a version quad.
2. On Linux, take the version from the Vulkan driver info probe from GPU-13, which reports something like `Mesa 24.0.9`, and fall back to `glxinfo` output when Vulkan is absent.
3. Attach it to the adapter that the probe matched by PCI bus ID, not to the first adapter, because a two-GPU machine will otherwise report the wrong driver.
4. Record the source in the detail so a mismatch across OSes is diagnosable.

## Verification

- A captured `glxinfo` fixture and a captured Vulkan driver-info fixture assert the strings.
- A two-adapter fixture asserts each version lands on the right frame.
- Live comparison against `glxinfo | grep OpenGL` and `Win32_VideoController.DriverVersion`.
