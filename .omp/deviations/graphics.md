# Graphics deviations

## GPU-01: Windows enumeration without WMI or DXGI

**Item**: GPU-01, card enumeration and selection.

**Asked**: `Win32_VideoController` through WMI, falling back to DXGI `EnumAdapters`.

**Shipped**: the `pkg/pci` registry view over `SYSTEM\CurrentControlSet\Enum\PCI`, filtered on class `0x030000`. `pkg/gpu` has no WMI or COM code.

**Why**: the registry carries the PCI class code in `CompatibleIDs` (`PCI\CC_0300`), which WMI does not expose, and it is the source the chipset row already uses. Friendly names arrive from `pci.ids` in GPU-02 on both OSes, so WMI names would only make Linux and Windows print different strings for the same card. It also avoids a second copy of `pkg/hwmon`'s COM boilerplate.

**Risk**: the Windows path has only been cross-compiled, never run. Adapters with no PCI function, such as some virtual or WDDM-only devices, will not appear at all.

## GPU-02: Windows name fallback

**Item**: GPU-02, vendor and model names.

**Asked**: fall back to `Win32_VideoController.Name` on Windows when the table has no entry.

**Shipped**: vendor id as `0xVVVV` and model as `0xVVVV:0xDDDD` on both OSes.

**Why**: there is no WMI query in this tree, following GPU-01.

**Risk**: a Windows card missing from `pci.ids` shows hex instead of the vendor's own marketing string.

## GPU-03: no Bumblebee detection

**Item**: GPU-03, kernel driver.

**Asked**: map the driver name to an enum, including the Bumblebee variants detected through `optirun --status`.

**Shipped**: the `driver` symlink target's base name mapped through a table for amdgpu, radeon, i915, xe, nouveau, and nvidia. No `optirun` call.

**Why**: `optirun` is not a dependency of this project and shelling out to it on every refresh is not worth it for a laptop-only configuration.

**Risk**: a Bumblebee system reports the active driver only, without the offload variant CPU-X distinguishes.

## GPU-07: Windows VBIOS row is empty

**Item**: GPU-07, VBIOS version.

**Asked**: `Win32_VideoController.VideoBIOSVersion` on Windows.

**Shipped**: empty on Windows. Linux reads `vbios_version`, then an `nvidia-smi` CSV.

**Why**: no WMI in the tree, following GPU-01.

**Risk**: a Windows dump cannot be used to chase a firmware fix.

## GPU-11: no DXGI VRAM query

**Item**: GPU-11, VRAM used over total.

**Asked**: `IDXGIAdapter3::QueryVideoMemoryInfo` on Windows.

**Shipped**: `StateUnavailable` on Windows. Linux reads `mem_info_vram_used` and `mem_info_vram_total`.

**Why**: DXGI needs COM and cgo-free bindings this tree does not have, and the row is Linux-first.

**Risk**: the Memory row is missing from every Windows graphics dump.

## GPU-13: probes run tools, not loaders

**Item**: GPU-13, API versions.

**Asked**: EGL, Vulkan, and OpenCL loaders, each probe in a child process so a broken driver cannot hang the tool.

**Shipped**: child processes of `glxinfo -B`, `vulkaninfo`, and `clinfo --raw`, each with a 2 second timeout, cached once per process. Ray tracing is the `VK_KHR_ray_tracing_pipeline` token in the Vulkan output.

**Why**: this tree does not use cgo, so it cannot `dlopen` the loaders directly. External tools are the only cgo-free route, and running them as children with a timeout satisfies the hang requirement.

**Risk**: the rows depend on those tools being installed. `glxinfo` needs a display, so a headless run reports Unknown for OpenGL. A machine with the loaders but not the tools reports nothing.

## GPU-14: hidden tab mechanism

**Item**: GPU-14, settings switch that hides the whole tab when no adapter is found.

**Asked**: a settings switch, without naming the mechanism.

**Shipped**: `Tab.Hidden` on the model plus the `hide_empty_graphics` key, default true. The table, tree, JSON, and TUI tab list skip hidden tabs.

**Why**: the tab list is fixed in `model.tabOrder`, so hiding needed a flag the renderers honor rather than a new collector registry.

**Risk**: a collector that hides its tab while the TUI is pointed at it moves the selection to a different tab on the next refresh.
