# Roadmap from eleven fields to CPU-X parity

The order below is chosen so each milestone ends with a binary that runs, a diff a reviewer can read, and a test that fails if the milestone regresses. Milestones are sequential because later collectors reuse the model and the renderers from earlier ones.

The effort column is relative, not a calendar estimate. It counts the distinct sources to write and the fixtures to capture.

## M0: the model and the tree renderer

**Deliverable:** `internal/model` with `Data`, `Tab`, `Frame`, `Label`, and `Value`, plus `internal/format` for units and `internal/render/tree`. `system info` fills a model and prints through the renderer. The cutover itself kept the old borderless layout, and a later change replaced it with section boxes (ADR-002).

**Reads:** nothing new.

**Proves:** the current test suite stays green, and a new golden test pins the exact `system info` output.

**Effort:** small.

## M1: System tab parity

**Deliverable:** kernel release, uptime, memory used, buffers, cached, free, and swap. `pkg/sysinfo` grows a collector per row and a `/proc/meminfo` parser with a fixture test.

**Reads:** `/proc/meminfo`, `/proc/uptime`, `uname` on Linux; `GlobalMemoryStatusEx`, `GetTickCount64`, registry version on Windows.

**Proves:** a fixture-driven parser test, and a dump compared field by field against `cpu-x --dump` on the same machine.

**Effort:** small. This is the tab closest to what exists.

## M2: CPU identification

**Deliverable:** the Processor frame on the CPU tab. Vendor, codename, package, technology, specification, family, model, stepping, and the ARM equivalents, instruction sets, cores, threads, and the multi-type split for hybrid CPUs.

**Reads:** CPUID leaves 0, 1, 4, 7, `0x1A`, `0x40000000`-`0x40000005`, `0x80000001`, `0x80000005`, `0x80000006`, `0x8000001E`; a curated codename table keyed by `(vendor, family, model)`; DMI Type 4 for the socket.

**Proves:** a CPUID fixture format. CPU-X has `CPUX_CPUID_RAW` for exactly this reason, and the Go port should accept the same idea: a file of leaf and subleaf dumps that the parser turns into a full Processor frame. Then the same input must produce the same labels on Linux and Windows.

**Effort:** large. The codename table alone is a data project, and the CPUID reads are the only per-architecture code in the tree.

## M3: Clocks, caches, temperature, and voltage

**Deliverable:** Core Speed, Multiplier, Bus Speed, Usage, all four cache labels on the CPU tab, L4 on the Caches tab, and the temperature and voltage rows.

**Reads:** sysfs `cpufreq`, `/proc/stat`, CPUID cache leaves, sysfs `cache/index*`, hwmon with the four driver rules CPU-X uses (`coretemp`, `k8temp`, `k10temp`, `zenpower`), and MSR `0x1B`, `0xC0010062`, and the voltage and temperature MSRs through the privileged interface.

**Proves:** hwmon fixture tests per driver label, a `/proc/stat` delta test with two captured snapshots, and a cache descriptor test against the CPUID fixture from M2.

**Effort:** medium. The MSR path needs M6 first if the privileged interface does not exist yet; until then the hwmon fallback fills the same labels.

## M4: Motherboard and DMI

**Deliverable:** the Motherboard tab, with board, BIOS, chipset, and the ROM size and EFI PK rows.

**Reads:** SMBIOS tables parsed in `pkg/dmi`, with `sysfs` DMI strings as the non-root fallback, plus PCI class `0x060100` for the chipset.

**Proves:** a DMI fixture from a captured binary table. Store one real `DMI` table per machine class in `testdata` and assert every field. This is the one place where a binary fixture is unavoidable.

**Effort:** medium. The parser is mechanical; the edge cases are the string table and the OEM-specific types.

## M5: Memory modules

**Deliverable:** the Memory tab, one frame per DIMM with all ten labels, and the speed and voltage composite formatting CPU-X uses.

**Reads:** DMI Type 17 through the M4 parser, `Win32_PhysicalMemory` on Windows.

**Proves:** the same DMI fixture as M4 extended with Type 17, and a formatting test for the `configured / max` and `min / configured / max` composites.

**Effort:** small once M4 lands. It is one more structure in the parser.

## M6: the privileged helper

**Deliverable:** a root helper process on Linux, reached over a Unix socket, with a Polkit policy file and the four read verbs (MSR, PCI config, SMBus, module load). A stub implementation on Windows that reports unavailability.

**Reads:** whatever the caller asks for.

**Proves:** the helper runs as root and refuses a request from a non-root caller without a policy grant; the four verbs round-trip against fixtures; a Windows build compiles and every privileged collector reports `StateUnavailable`.

**Effort:** medium. The Polkit wiring is the fiddly part and is best copied from CPU-X’s policy file.

## M7: PCI, graphics, and API versions

**Deliverable:** the Graphics tab. Adapter enumeration, vendor and model through a `pci.ids` copy, kernel driver, UMD version, device ID, VBIOS, interface, temperature, usage, voltage, power, clocks, VRAM used, Resizable BAR, and the OpenGL, Vulkan, and OpenCL versions.

**Reads:** sysfs DRM and hwmon, `nvidia-smi`, `radeon_pm_info`, nouveau `pstate`, EGL, Vulkan, and OpenCL loaders. On Windows, `Win32_VideoController` and DXGI.

**Proves:** the CPU-X test harness rebuilt in Go. Capture real `nvidia-smi`, `radeon_pm_info`, `pp_dpm_sclk`, and nouveau `pstate` output, run the parser over them, and diff against expected values. That is exactly what `tests/awk` and `tests/grep` do for CPU-X, and it is the only way to test these paths without the hardware.

**Effort:** large. Each driver path is a separate parser and a separate fixture, and the loader probes must run out of process because a broken driver can hang them.

## M8: Benchmarks

**Deliverable:** the Bench tab. Slow and fast prime loops, thread count, duration, per-thread affinity, and live score and state.

**Reads:** nothing but the CPU.

**Proves:** a deterministic score for a fixed iteration count in the fast loop, and a duration test that stops within a second of the requested bound.

**Effort:** small.

## M9: Interfaces and reports

**Deliverable:** the full CLI surface, the TUI, and the four renderers. `--dump` matches CPU-X’s tree shape, `--json` is stable, `--html` writes a static report, and the TUI covers all eight tabs with the four keymaps.

**Reads:** nothing new.

**Proves:** a golden test per renderer over a fixed model, and a CLI test for every flag, since every flag is part of CPU-X’s documented surface.

**Effort:** medium. The TUI is the most code and the least risk.

## M10: the CPU-Z delta

**Deliverable:** the memory controller timings, SPD tables, per-core clocks and temperatures, microcode, P-states, timers, monitors, storage, and USB.

This is explicitly after parity. It is listed so the model does not block it: every item is a new frame in an existing tab or a new tab, and none of it requires changing the model or the renderers.

## Ordering constraint worth stating

M2 and M3 look independent and are not. The cache labels on the CPU tab come from CPUID, the Caches tab reuses the same descriptors plus a benchmark, and the benchmark needs cache sizes to size its working set. Building the Caches tab before M2 means rebuilding it after.

M4 and M5 are the opposite: DMI lands once and both tabs consume it.

## What parity does not include

Three items from this plan are permanently out of scope, and the roadmap stops before them:

- SPD EEPROM and memory timings, because they need a kernel driver on Windows and are not in CPU-X
- online validation, because it is a server product
- FreeBSD support, because the target list is Linux and Windows

The plan also excludes the CPU-X GTK interface. Rebuilding GTK in Go means either cgo bindings or a new toolkit, and the TUI plus the report formats cover the same data. If a GUI is wanted later, it reads the same model and does not change any collector.
