# GPU-13: API versions: OpenGL, Vulkan, OpenCL, Vulkan RT

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Four capability rows. Each loader can hang or crash on a broken driver, which is why CPU-X runs each probe in a short-lived child process, and that isolation is the main design decision here.

## How to do it

1. Create `internal/probe/probe.go` with a runner that executes a helper binary or the same binary with a hidden subcommand, captures stdout as JSON, and kills it after a timeout.
2. Implement one prober per API: EGL for OpenGL, the Vulkan loader for the Vulkan version and the ray-tracing extension flag, and the OpenCL loader for its version.
3. Match the probed device to the adapter by PCI bus ID, so a two-GPU machine attributes each version correctly.
4. Cache per adapter, since these values do not change while the process runs.
5. On Windows, the same loaders are available; the child-process isolation matters even more there because a bad driver bug takes down the whole machine’s graphics stack.

Implemented as child-process probes of `glxinfo -B`, `vulkaninfo`, and `clinfo --raw` with a 2 second timeout each and one cached probe per process, rather than dlopening the EGL, Vulkan, and OpenCL loaders, because cgo is not used here. Ray tracing comes from the `VK_KHR_ray_tracing_pipeline` token in the Vulkan output. Windows renders `StateUnavailable`.

## Verification

- A stub probe returning fixed versions asserts the four rows.
- A probe that exceeds the timeout asserts the rows become unknown and the parent continues, which is the property the isolation exists for.
- A machine without Vulkan asserts the OpenGL row still fills and the Vulkan rows are empty.
- Live comparison against `vulkaninfo --summary`, `clinfo | grep 'Version'`, and `glxinfo | grep OpenGL`.
