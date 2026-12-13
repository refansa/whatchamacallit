# Work breakdown for CPU-X parity

This file turns every row of [04-gap-cpux.md](04-gap-cpux.md) into one tracked work item. Each item has a stable ID, the smallest source that produces it on each target OS, its prerequisites, the milestone from [07-roadmap.md](07-roadmap.md), and the observable result that closes it.

An item is done when the field appears in `--dump` with a real value on the target OS, and a test fails if it disappears. Reporting `StateUnavailable` is only acceptable where the gap table says the source does not exist.

## Counts

| Area | Rows in the gap table | Items needing work | Milestone |
| --- | --- | --- | --- |
| Platform foundations | 12 | 16 | M0, M6, M9 |
| CPU | 20 | 20 | M2, M3 |
| Caches | 4 | 4 | M3 |
| Motherboard | 9 | 9 | M4 |
| Memory | 8 | 8 | M5 |
| System | 6 | 5 | M1 |
| Graphics | 14 | 14 | M7 |
| Bench | 4 | 4 | M8 |
| About | 3 | 3 | M9 |
| Post-parity extensions | 0 | 1 | after parity |
| Total | 80 | 84 | |

The gap table has 80 rows: 68 field rows and 12 cross-cutting rows. The cross-cutting rows became the twelve `PLT` items. `PLT-13` (TUI scrolling), `PLT-14` (helper autostart), `PLT-15` (privileged DMI read), and `PLT-16` (DMI fallback) are additional platform items and have no gap-table rows. Of the 68 field rows, 67 need implementation and became the per-tab items. Hostname is the one exception: it already ships, so it is tracked as **SYS-00** with no work.

## Critical path

Four platform items gate almost everything, so they start first and nothing else is scheduled ahead of them:

`PLT-01` (field model) → `PLT-04` (multi-instance) → `PLT-02` (per-field state) → `PLT-03` (formatting)

`PLT-05` (privileged helper) gates `CPU-05` (voltage), `CPU-19` (BCLK through MSR), and the MSR half of `CPU-11`. Every one of those has a non-root source in the gap table, so they land with the fallback first and the MSR path second.

`EXTEND-01` is not on the parity path. It depends on every open item, records the incomplete codename table that `CPU-02` deliberately left partial, and is scheduled only after parity closes.

Two field-level items are roots for their own chains. `CPU-01` (CPUID read and architecture switch) gates `CPU-06`, `CPU-07` through `CPU-10`, `CPU-12`, and `CPU-20`. `MB-01` (SMBIOS parser) gates `CPU-03`, `MB-04`, and `MEM-01`, and `MB-09` introduces the `pci.ids` table that `GPU-02` reuses. `CPU-14` (topology) gates `CPU-12`, `CPU-15`, `CPU-17`, and `CPU-20`, and `GPU-03` (driver detection) gates `GPU-09`. These edges are recorded in the table below, so the ready set is computed rather than guessed.

## Platform foundations

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| PLT-01 | Add `internal/model` with `Data`, `Tab`, `Frame`, `Label`, `Value`, and the three-state `State`. Rewire `system info` to fill a model and print through `render.NewTable`. | none | none | - | M0 | `system info` output byte-identical to the pre-change binary |
| PLT-02 | Replace abort-on-first-error with per-field fill. Each collector writes what it can and sets `StateUnknown` on the rest. | none | none | PLT-01 | M0 | stub-collector test: every field unknown, command exits 0 |
| PLT-03 | Add `internal/format`: SI and binary prefixes, the four temperature units, CPUID hex or decimal, the speed and voltage composites CPU-X uses (`configured / max`, `min / configured / max`). | none | none | PLT-01 | M0 | table test per formatter, values copied from a real `cpu-x --dump` |
| PLT-04 | Make tabs hold slices of frames instead of one frame, so one CPU type, DIMM, or card is one entry. | none | none | PLT-01 | M0 | two-DIMM and two-card render test |
| PLT-05 | Build the privileged helper: root process, Unix socket, Polkit policy, and four verbs (MSR, PCI config, SMBus, module load). Windows build returns a stub. | `/dev/cpu/*/msr`, `/sys/bus/pci`, `/dev/i2c-*` | none, stub only | PLT-02 | M6 | policy refuses a non-root caller; verbs round-trip against fixtures |
| PLT-06 | Add `--type`, `--core`, `--stick`, `--gpu` selection flags, with the bounds checks CPU-X does. | none | none | PLT-04 | M9 | each flag selects the right frame, out-of-range falls back to 0 with a warning |
| PLT-07 | Add `--dump` in CPU-X tree shape, plus `--json`. | none | none | PLT-01 | M9 | golden tree and JSON over a fixed model |
| PLT-08 | Add the text UI and the static HTML report over the same model. | none | none | PLT-07 | M9 | eight tabs reachable, all four keymaps, no field missing versus `--dump` |
| PLT-09 | Add configuration: a file plus environment variables, including a bus-clock override and a per-subsystem disable switch, and a `collect.All()` collector registry that the whole-model renderers consume. | none | none | PLT-03 | M9 | override changes the dump; disabling a subsystem flips its fields to unavailable |
| PLT-10 | Add levelled logging to stderr and an optional log file, and an issue-report mode that writes diagnostics to a file. | none | none | PLT-02 | M9 | a forced field failure appears in the log with the source path |
| PLT-11 | Add message catalogs. This is out of parity scope unless requested; keep every user-visible string behind one lookup so it stays cheap to add. | none | none | PLT-08 | M9 | no literal user string outside the catalog |
| PLT-12 | Build the fixture harness: one parser test per source, CPUID and DMI binary fixtures, and the expected-known table the parity job reads. | none | none | PLT-03, CPU-01, MB-01 | M10 | A table row names a field no collector emits |
| PLT-13 | Give the TUI a vertical scroll offset, clip frames to the content viewport, scroll with Up and Down, and show the position in the footer. | none | none | PLT-08 | M9 | the last frame of a tab taller than the terminal is reachable with Up, Down, or End, and no frame line covers the tab bar, separator, or footer |
| PLT-14 | Start the privileged helper at CLI launch by default, pass the socket path through pkexec, wait for it, and warn without aborting on failure. | none | none | PLT-05, PLT-09 | M9 | the default starts the helper once, a cancelled prompt warns and falls back, an already running helper is not relaunched, and daemon_autostart=false opts out |
| PLT-15 | Add a bounded privileged DMI table read to the helper so the parser can read the raw SMBIOS tables without running the CLI as root. | none | none | PLT-05, PLT-14 | M9 | the helper returns the two DMI files and rejects any other path, and the protocol round trip covers the new verb |
| PLT-16 | Make pkg/dmi fall back to the helper on a permission error so the DMI-backed tabs fill without root, with the shared startup check ensuring the helper. | none | none | PLT-15, MEM-01, MB-01 | M4, M5 | memory and motherboard render their SMBIOS rows as an unprivileged user with the helper running, and still render them unavailable when WHA_DISABLE=dmi |

## CPU tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| CPU-01 | Vendor label from the CPUID leaf 0 vendor string, mapped through a 29-entry table that matches CPU-X names. Adds the `cpu` command. | CPUID leaf 0, or `/proc/cpuinfo` `vendor_id` | registry `CentralProcessor\0\VendorIdentifier` | PLT-03 | M2 | CPUID fixture per vendor |
| CPU-02 | Code Name label plus the curated `(vendor, family, model)` table it needs. Expect this to be the largest data item. | table keyed by family/model/stepping | `Win32_Processor.Name` plus the same table | CPU-07, CPU-08 | M2 | fixture rows for Intel hybrid, AMD Zen, one legacy AMD |
| CPU-03 | Package label. Use DMI Type 4 `Socket Designation`, then a socket table when firmware reports `CPU` or `SOCKET 0`. Rides the DMI parser that MB-01 introduces. | dmidecode Type 4, then socket table | `Win32_Processor.SocketDesignation` | MB-01, CPU-02 | M4 | DMI fixture with a generic socket, plus one with a real one |
| CPU-04 | Technology label, for example `12 nm`, from CPUID or the curated table. | `/proc/cpuinfo` `cpu family` table, or CPUID `0x8000001E` on AMD | CPUID leaf 4 or curated table | CPU-02 | M2 | fixture per vendor |
| CPU-05 | Voltage label. Start with the hwmon fallback, then add the MSR read when the helper lands. | MSR `INFO_VOLTAGE`, else hwmon `in*_input` | `VoltageCaps` is a capsule only; leave unavailable | PLT-05, CPU-11 | M3 | hwmon fixture; unknown state on Windows recorded in the capability matrix |
| CPU-06 | Specification label from the brand string, trimmed of the trailing spaces firmware pads with. | `/proc/cpuinfo` `model name` | registry `ProcessorNameString` | PLT-03, CPU-01 | M2 | fixture per vendor |
| CPU-07 | Family and Display Family, including the extended-family arithmetic. | CPUID leaf 1 EAX bits 8-11 and `0x80000001` EAX bits 20-27 | registry `Identifier`, or CPUID | CPU-01 | M2 | CPUID fixture with extended family set |
| CPU-08 | Model and Display Model, including the extended-model shift. | CPUID leaf 1 EAX bits 4-7 and 16-19 | same as Linux | CPU-07 | M2 | CPUID fixture per model family |
| CPU-09 | Stepping label. | CPUID leaf 1 EAX bits 0-3 | `Update Revision`, or CPUID | CPU-01 | M2 | fixture |
| CPU-10 | ARM identity quadruple: Implementer, Variant, Part Number, Revision, sharing the slot the x86 quadruple occupies. | CPUID `0x40000000`-`0x40000005`, else `/proc/cpuinfo` | ARM64 registry plus CPUID | PLT-01, CPU-01 | M2 | ARM64 fixture; x86 build never renders these rows |
| CPU-11 | Temperature label, with the four driver rules CPU-X uses for label matching. | hwmon `coretemp`, `k8temp`, `k10temp`, `zenpower` | WMI thermal zone; unknown for per-core | PLT-03 | M3 | one hwmon fixture per driver, including the `Tdie` and `Core N` labels |
| CPU-12 | Instruction set string, comma separated, with the `HT` or `SMT` prefix when threads exceed cores. | CPUID feature leaves and `x/sys/cpu` | same | CPU-07, CPU-15 | M2 | fixture for one Intel and one AMD flag set |
| CPU-13 | Cache labels on the CPU tab: L1 Data, L1 Inst., Level 2, Level 3, in the `8 x 32 KB, 8-way` form. Renders the same parse that CAC-01 owns, so the read happens once. | CPUID cache leaves | `GetLogicalProcessorInformationEx` | CAC-01 | M3 | shares the CAC-01 fixture |
| CPU-14 | Cores label. | sysfs topology, or `runtime.NumCPU` with a topology walk | `RelationProcessorCore` | PLT-04 | M2 | fixture for a 2-core and a 16-core machine |
| CPU-15 | Threads label. | `runtime.NumCPU` and `/proc/cpuinfo` siblings | `LTP_PC_SMT`, or `runtime.NumCPU` | CPU-14 | M2 | fixture where SMT is on and off |
| CPU-16 | CPU usage percentage from a `/proc/stat` delta, formatted `%6.2f %`. | `/proc/stat` | `GetSystemTimes` | PLT-03 | M3 | two captured snapshots, expected value within tolerance |
| CPU-17 | Core Speed label in MHz, read for the selected core. | `/sys/devices/system/cpu/cpuN/cpufreq/scaling_cur_freq` | registry `~MHz`, `CallNtPowerInformation` | PLT-06, CPU-14 | M3 | fixture plus a live read |
| CPU-18 | Multiplier label in the `x 39.75 (22.00-40.00)` form, computed from speed over base clock. | `base_frequency`, or computed from DMI `External Clock` | registry `~MHz` over base clock | CPU-17, CPU-19 | M3 | formatting test with min and max known, and with either missing |
| CPU-19 | Bus Speed label, with the documented override. | DMI Type 4 `External Clock`, else MSR `0xCE`, else override | SMBIOS Type 4 `Current Speed` over max ratio | PLT-09, PLT-05 | M3 | fixture plus an override test |
| CPU-20 | Multiple CPU types: one frame per core type, with the P-core and E-core naming, and hybrid detection. | CPUID leaf `0x1A`, sysfs core type on Linux 5.16+ | `EfficiencyClass` in `GetLogicalProcessorInformationEx` | PLT-04, CPU-14, CPU-01 | M2 | fixture from a hybrid Intel part |

## Caches tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| CAC-01 | Own the CPUID cache parse, then expose per-level descriptors: size, instance count, associativity, line size, L1 through L4. Adds the `caches` command. | CPUID cache leaves, cross-checked against sysfs `cache/index*` | `RelationCache` | CPU-07 | M3 | CPUID fixture with L1D, L1I, L2, L3 |
| CAC-02 | L4 row, present only when the CPU reports one. | CPUID leaf `0x04` level 4 | same | CAC-01 | M3 | fixture with L4, and one without |
| CAC-03 | Cache speed measurement per level, in MB/s, run off the UI thread. | memory-level parallelism benchmark, portable | same | CAC-01 | M3 | benchmark over a fixed working set returns a stable number within tolerance |
| CAC-04 | Test selector: the 30 test names, the selected index, and `(unavailable)` marking for unsupported instructions. | constant list | same | CAC-03 | M3 | unit test over the name table and the index bounds |

## Motherboard tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| MB-01 | Bring in the SMBIOS table parser and read Board Manufacturer through it. Every other MB and MEM item reads the same parsed table. Adds the `motherboard` command. | `board_vendor`, else DMI Type 2 | `Win32_BaseBoard.Manufacturer` | PLT-05 | M4 | DMI fixture |
| MB-02 | Board Model. | `board_name` | `Win32_BaseBoard.Product` | MB-01 | M4 | same fixture |
| MB-03 | Board Revision. | `board_version` | `Win32_BaseBoard.Version` | MB-01 | M4 | same fixture |
| MB-04 | BIOS Brand. | `bios_vendor`, else DMI Type 0 | `Win32_BIOS.Manufacturer` | PLT-05, MB-01 | M4 | same fixture |
| MB-05 | BIOS Version. | `bios_version` | `SMBIOSBIOSVersion` | MB-04 | M4 | same fixture |
| MB-06 | BIOS Date, normalized from the DMI `MM/DD/YYYY` string. | `bios_date` | `Win32_BIOS.ReleaseDate` | MB-04 | M4 | same fixture, including a malformed date |
| MB-07 | ROM Size with a unit. | DMI Type 0 `ROM Size` | `Win32_BIOS.RomSize` | MB-05 | M4 | same fixture |
| MB-08 | EFI Platform Key subject and issuer. Windows has no source, so this row reports unavailable there. | `efi-readvar -v PK` | none | PLT-05 | M4 | captured `efi-readvar` output; unavailable state asserted on Windows |
| MB-09 | Chipset Vendor and Model from the LPC bridge, plus the device-name table both OSes need. | PCI class `0x060100` | `Win32_PnPEntity`, or device ID table | PLT-05 | M4 | PCI fixture with one AMD and one Intel bridge |

## Memory tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| MEM-01 | Per-stick Manufacturer, one frame per DIMM. Adds the `memory` command. | DMI Type 17, else sysfs DMI | `Win32_PhysicalMemory.Manufacturer` | PLT-04, MB-01 | M5 | DMI fixture with two sticks |
| MEM-02 | Part Number. | DMI Type 17 | `PartNumber` | MEM-01 | M5 | same fixture |
| MEM-03 | Type and Type Detail, mapped from the SMBIOS enums to CPU-X wording. | DMI Type 17 | `SMBIOSMemoryType`, `MemoryType` | MEM-01 | M5 | fixture per memory generation |
| MEM-04 | Device Locator and Bank Locator. | DMI Type 17 | `DeviceLocator`, `BankLabel` | MEM-01 | M5 | same fixture |
| MEM-05 | Size with a unit. | DMI Type 17 | `Capacity` | MEM-01 | M5 | same fixture; one empty slot must not render a frame |
| MEM-06 | Rank. | DMI Type 17 | `Attributes` bits, or SMBIOS `Rank` | MEM-01 | M5 | same fixture |
| MEM-07 | Speed in the `configured / max` composite, skipping the parts firmware leaves empty. | DMI Type 17 | `Speed`, `ConfiguredClockSpeed` | MEM-01, PLT-03 | M5 | formatting test with both, one, and neither present |
| MEM-08 | Voltage in the `min / configured / max` composite. | DMI Type 17 | `ConfiguredVoltage`, `MinVoltage`, `MaxVoltage` | MEM-07 | M5 | same three cases |

## System tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| SYS-00 | Hostname. Already shipped, no work. Keep it as the one row of the gap table marked **have**. | `os.Hostname` | `os.Hostname` | - | - | existing behaviour |
| SYS-01 | OS Name. Linux already matches; add the Windows product name. | `/etc/os-release` `PRETTY_NAME` | registry `CurrentVersion\ProductName` | PLT-03 | M1 | fixture per distro, plus one Windows registry capture |
| SYS-02 | Kernel. Replace the `runtime.GOOS` string with a real kernel release. | `uname` release | `RtlGetVersion` build | PLT-03 | M1 | fixture per OS |
| SYS-03 | Uptime in days, hours, minutes, seconds. | `/proc/uptime` | `GetTickCount64` | PLT-03 | M1 | parser fixture, and a value within 2s of the system clock |
| SYS-04 | Memory Used, Buffers, Cached, Free, each as `X.XX GiB / Y.YY GiB` with one prefix chosen from total. | `/proc/meminfo` | `GlobalMemoryStatusEx` | PLT-03 | M1 | fixture for a machine with and without buffers |
| SYS-05 | Swap used and total, hidden when there is no swap file. | `/proc/meminfo` | `GlobalMemoryStatusEx` or `Win32_PageFileUsage` | SYS-04 | M1 | fixture with zero swap |

## Graphics tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| GPU-01 | Card enumeration, one frame per adapter, with the selected card index. Adds the `graphics` command. | `/sys/class/drm/card*`, or PCI class `0x030000` | `Win32_VideoController`, or DXGI | PLT-04, PLT-06 | M7 | fixture with one and two adapters |
| GPU-02 | Vendor and Model through the device-name table. | PCI IDs through `pci.ids` | `Name`, `AdapterCompatibility` | GPU-01, MB-09 | M7 | `pci.ids` subset fixture |
| GPU-03 | Kernel Driver name, reported as unavailable on Windows where the concept does not apply. | `readlink /sys/bus/pci/devices/*/driver` | none | GPU-01 | M7 | sysfs fixture; unavailable state asserted on Windows |
| GPU-04 | UMD Version. | `glxinfo`, Vulkan driver info, or OpenCL | `DriverVersion` | GPU-13 | M7 | captured tool output |
| GPU-05 | Compute Unit count with the `CU`, `WGP`, or `EU` suffix. | OpenCL `CL_DEVICE_MAX_COMPUTE_UNITS` | same | GPU-13 | M7 | OpenCL stub returning a fixed count |
| GPU-06 | Device ID as `vendor:device`. | PCI IDs | `PNPDeviceID` | GPU-01 | M7 | fixture |
| GPU-07 | VBIOS Version. | `vbios_version`, or `nvidia-smi` | `VideoBIOSVersion` | GPU-01 | M7 | fixture per vendor |
| GPU-08 | Interface as `PCIe Gen3x16 (current) / Gen4x16 (max)`. | `current_link_speed` and `current_link_width` | no config-space access; report what WMI gives or unavailable | GPU-01 | M7 | sysfs fixture, including a card at reduced width |
| GPU-09 | Temperature, Usage, Core Voltage, and Power Average, per driver. | hwmon and vendor tools as CPU-X does | vendor SDK; no generic source | PLT-05, GPU-01, GPU-03 | M7 | the CPU-X sample set: `nvidia-smi`, `radeon_pm_info`, `pp_dpm_sclk` |
| GPU-10 | Core Clock and Memory Clock, with the zero-value guard CPU-X added for `#301`. | `freq1_input`, `freq2_input`, `nvidia-smi` | vendor SDK | GPU-09 | M7 | same samples, plus a zero reading |
| GPU-11 | Memory Used over total VRAM. | `mem_info_vram_used`, `mem_info_vram_total` | `QueryVideoMemoryInfo` | GPU-01 | M7 | sysfs fixture |
| GPU-12 | Resizable BAR flag, inferred from VRAM size against BAR size. | BAR size in sysfs | `D3D12_FEATURE_D3D12_OPTIONS` or vendor API | GPU-11 | M7 | fixtures for enabled and disabled |
| GPU-13 | API versions: OpenGL, Vulkan, OpenCL, and the Vulkan ray tracing flag. Run each probe in a child process so a broken driver cannot hang the tool. | EGL, Vulkan, OpenCL loaders | same loaders | GPU-01 | M7 | stub loader returning fixed versions, plus one probe that times out |
| GPU-14 | Settings switch that hides the whole tab when no adapter is found, as CPU-X does. | none | none | GPU-01, PLT-09 | M7 | dump omits the tab when the switch is off |

## Bench tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| BEN-01 | Slow and fast prime loops with a shared counter, plus the score and state labels and the remaining-time wording. Adds the `bench` command. | portable Go | portable Go | PLT-03 | M8 | fixed iteration count gives a deterministic score; state moves inactive to active to inactive |
| BEN-02 | Threads parameter, bounded by logical CPU count. | `runtime.NumCPU` | `runtime.NumCPU` | BEN-01 | M8 | bounds test at 0 and at count plus 1 |
| BEN-03 | Duration parameter in minutes, bounded under 1440, with a stop within a second of the bound. | user input | user input | BEN-01 | M8 | 1-minute run stops in 60s plus or minus 1s |
| BEN-04 | Per-thread affinity so each worker pins to one logical CPU. | `sched_setaffinity` | `SetThreadAffinityMask` | BEN-02 | M8 | run on a 2-core machine and assert two distinct pins |

## About tab

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| ABT-01 | Version, author, and site from build-time constants. | none | none | PLT-07 | M9 | dump matches the build metadata |
| ABT-02 | License name, copyright, and warranty text. | static | static | ABT-01 | M9 | golden dump |
| ABT-03 | `--version` banner that lists the Go version and each optional dependency that was found at runtime. | none | none | PLT-10, ABT-01 | M9 | run on a machine with and without each dependency |

## Post-parity extensions

These items are outside the gap-table count. They do not block parity and must not be started before every item above closes.

| ID | Work item | Linux | Windows | Depends on | Milestone | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| EXTEND-01 | Complete the codename table beyond the `CPU-02` seed. The shipped CSV has 33 rows over 19 keys against roughly 888 libcpuid rows, so Meteor Lake, Arrow Lake, Lunar Lake, Turin, Strix Point, Krackan Point, and Strix Halo are absent. | none | none | every open item (listed in the item file) | after parity | coverage report shows the represented-key count grows, and fixtures resolve each new generation |

## Cross-cutting rows to caps map

The twelve cross-cutting rows of the gap table do not sit under a tab, so here is the one-to-one mapping.

| Gap row | Item |
| --- | --- |
| Field model | PLT-01 |
| Field error handling | PLT-02 |
| Units | PLT-03 |
| Multi-instance data | PLT-04 |
| Privileged reads | PLT-05 |
| Selection | PLT-06 |
| Structured output | PLT-07 |
| Output modes | PLT-08 |
| Configuration | PLT-09 |
| Logging | PLT-10 |
| Localization | PLT-11 |
| Tests | PLT-12 |

## Recording progress

Each gap-table item maps to exactly one row in [04-gap-cpux.md](04-gap-cpux.md), so parity progress is countable: 84 work items; seventy are done and 14 are open. `SYS-00` is counted among the open items but already ships and needs no work. `PLT-13`, `PLT-14`, `PLT-15`, `PLT-16`, and `EXTEND-01` are outside the gap table and are excluded from parity progress. The `ISSUES-*` items track audit follow-ups from GitHub issues and are excluded as well.

The status of an item is one of five values, and every value except open needs a note in the item:

- **open**: no code
- **partial**: one OS done, or the fallback only
- **done**: field present on both target OSes, or explicitly unavailable with the reason recorded
- **blocked**: needs hardware or a decision the plan flags, such as a vendor SDK choice for Windows GPU monitoring
- **rejected**: declined by the maintainer, so no code is written and the item is not scheduled again
