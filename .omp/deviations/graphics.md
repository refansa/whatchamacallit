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

## GPU-04: UMD version from the display class registry

**Item**: GPU-04, UMD version.

**Asked**: `Win32_VideoController.DriverVersion` on Windows, Vulkan driver info on Linux with a `glxinfo` fallback, attached by PCI bus ID.

**Shipped**: the registry `DriverVersion` value of the display class subkey named by the adapter's `Enum\PCI` instance `Driver` value, on Windows, printed as the four-part version quad the registry stores rather than converted to a vendor marketing number. On Linux the row takes Vulkan `driverInfo`, then the OpenCL `Driver Version` from the same clinfo probe as GPU-05, then the Mesa or NVIDIA token from `glxinfo` only when the machine has a single adapter.

**Why**: no WMI or COM in this tree, following GPU-01, and the class subkey is the display device record WMI reads. The `glxinfo` fallback carries no bus ID, so on a multi-GPU machine it would attach one card's driver to another, which the item forbids.

**Risk**: the registry path is cross-compiled, never run. A reader comparing the row with the vendor support page sees the quad, not the short marketing version. The class-key lookup depends on the instance `Driver` value surviving driver reinstall, so a machine with a stale display class entry reports the old version or nothing.

## GPU-05: compute units through clinfo

**Item**: GPU-05, compute unit count.

**Asked**: `CL_DEVICE_MAX_COMPUTE_UNITS` through the OpenCL loader, matched by PCI bus ID, labelled `CU`, `WGP`, `EU`, or `SM`.

**Shipped**: parsing the `clinfo --raw` child process that GPU-13 already runs, cached once per process. Matching uses `Device PCI bus info (KHR)`, then `Device Topology (AMD)`, then the NVIDIA domain/bus/slot properties. The AMD suffix switches on `Graphics IP MAJOR (AMD)`, which clinfo reports.

**Why**: this tree is cgo-free, so the loader cannot be called directly. A missing AMD graphics IP keeps the default `CU`, which matches the pre-GFX10 branch the reference uses when the query fails. On Windows the PCI instance ID in `pkg/pci` carries no bus location, so only a single-adapter machine is matched.

**Risk**: a machine with the OpenCL runtime but without clinfo reports "OpenCL not available". A two-GPU Windows machine leaves the row empty. A clinfo build that omits the AMD extension reports `CU` for an RDNA card.

## GPU-09: live sensor sources

**Item**: GPU-09, temperature, usage, voltage, and power.

**Asked**: amdgpu hwmon `temp1_input`, `gpu_busy_percent`, `in0_input`, `power1_input` with millidegree, microvolt, microwatt divisors; radeon and nouveau hwmon temperature; nvidia-smi; one cached probe; rows that fail alone.

**Shipped**: amdgpu reads those files, with `power1_average` as the power fallback, and divides `in0_input` by 1000 because it is millivolts. radeon reads hwmon temperature and `/sys/kernel/debug/dri/<n>/radeon_pm_info`; nouveau reads hwmon temperature and `pstate`; nvidia-smi runs once per fill for every NVIDIA adapter and rows match on `pci.bus_id`. Windows reports each row unavailable.

**Why**: the hwmon interface defines `in*_input` as millivolts, so the item's microvolt divisor would report an 840 mV card as 840 V. The debugfs files need root and read as unknown otherwise. Live values must refresh for the TUI's per-tab refresh loop, so the vendor probe re-runs each fill instead of being frozen per process; only the API probe stays process-cached because versions do not change.

**Risk**: radeon and nouveau rows stay empty on an unprivileged run. A slow nvidia-smi is cut off at the two second bound and its rows go unknown for that refresh. A machine without nvidia-smi leaves the NVIDIA live rows empty, and a card with no hwmon directory leaves the hwmon rows empty.

## GPU-10: clocks beyond the item's driver list

**Item**: GPU-10, core and memory clocks.

**Asked**: amdgpu hwmon `freq1_input` and `freq2_input` in Hz, nvidia-smi `clocks.gr` and `clocks.mem`, i915 `gt_cur_freq_mhz`, a zero becomes unknown, and `%.0f MHz` through the shared helper.

**Shipped**: those, plus radeon `sclk`/`mclk` and nouveau `pstate` clocks from the same debugfs files GPU-09 reads. The zero guard applies to both clocks for every driver. `format.MHzInt` is the shared helper and right-aligns to four digits, as the CPU tab does.

**Why**: the per-driver table is shared with GPU-09 and those two drivers expose no hwmon frequency file. The reference reads the same debugfs values for them.

**Risk**: radeon and nouveau clocks need debugfs, so an unprivileged run leaves the rows empty. i915 memory clock is always unavailable because the driver exposes no such file.

## GPU-12: Resizable BAR from the sysfs resource list

**Item**: GPU-12, Resizable BAR.

**Asked**: compare the largest BAR against the VRAM total, enabled when 90 percent of the VRAM is at or below the BAR, and use `D3D12_FEATURE_D3D12_OPTIONS` or the vendor API on Windows.

**Shipped**: parses the largest non-zero region in the device `resource` file and compares `bar*10 >= vram*9` against `Adapter.VRAM.TotalBytes`. Windows reports unavailable.

**Why**: this tree has no COM or D3D12 bindings, following GPU-11. The sysfs resource list is the same data pciutils turns into BAR sizes, and taking the largest region avoids the per-vendor BAR index the reference hard-codes.

**Risk**: the Windows path is cross-compiled, never run. An unreadable `resource` file or an adapter with no VRAM total leaves the row empty rather than reporting a false Disabled.

## GPU-01: the registry instance is used as the PCI bus id

**Item**: GPU-01, card enumeration and selection.

**Asked**: enumerate adapters and report the PCI bus id.

**Shipped**: `pkg/pci/enum_windows.go` stores the `Enum\PCI` subkey name in `Device.Address`, and `pkg/gpu/gpu.go:82` copies it to `BusID` and `AdapterPaths.InstanceID`. The first Windows run printed `Bus 4&16866de7&0&0010`.

**Why**: the registry instance name is the only address the Windows enumeration produces, and the driver lookup in `pkg/gpu/enrich_windows.go` needs the same value.

**Risk**: the Bus row is wrong on every Windows machine, and probe matching by bus id cannot work if Windows probes are added later.

## GPU-02: pci.ids is never found on Windows

**Item**: GPU-02, vendor and model names.

**Asked**: friendly names from the table, with a Windows fallback to the vendor string.

**Shipped**: `pkg/pci/names.go:35` searches `/usr/share/hwdata` and `/usr/share/misc` only, so `SystemNames` returns `ErrNamesUnavailable` on Windows. The first run printed `Vendor 0x1002`, `Model 0x1002:0x675B`, and chipset `8086:1c5c`.

**Why**: no Windows path and no embedded copy of the table.

**Risk**: every Windows report shows raw IDs for the graphics card and the chipset. A registry `DeviceDesc` fallback or an embedded `pci.ids` is needed.

## GPU-02 closed: the table now ships

**Item**: GPU-02, vendor and model names.

**Asked**: friendly names from the table, with a Windows fallback to the vendor string.

**Shipped**: ENHANCE-10 embeds a `pci.ids` snapshot, so Windows resolves the card and the chipset from the same table as Linux, and ENHANCE-11 can refresh it.

**Why**: the missing Windows path was the whole gap, and an embedded table needed no registry workaround.

**Risk**: none for names. A card newer than the snapshot still prints hex until `--update-pci-ids` runs.
