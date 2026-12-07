# Gap: whatchamacallit versus CPU-X

CPU-X exposes roughly 120 user-visible fields across eight tabs. `whatchamacallit` exposes eleven, and three of those (UEFI, Secure Boot, HVCI) do not exist in CPU-X at all. The overlap is System name, kernel, hostname, and the five user fields, and even hostname is computed differently.

This page works tab by tab. Each row names the CPU-X field, says whether `whatchamacallit` has it, and names the source to add on each target OS. Sources are the smallest thing that produces the field, not a shopping list.

Legend for the status column: **have** means the field exists today with the same meaning; **partial** means a related field exists but the value or the formatting differs; **missing** means nothing equivalent exists.

## Tab CPU

| CPU-X field | Status | Linux source to add | Windows source to add |
| --- | --- | --- | --- |
| Vendor | missing | CPUID leaf 0 vendor string, or `/proc/cpuinfo` `vendor_id` | registry `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0\VendorIdentifier` |
| Code Name | missing | libcpuid-equivalent table keyed by family/model/stepping, or `/proc/cpuinfo` `model name` plus a curated table | WMI `Win32_Processor.Name` plus curated table; no CPUID codename is published as a field |
| Package | missing | dmidecode Type 4 `Socket Designation`, else socket table | WMI `Win32_Processor.SocketDesignation` |
| Technology | missing | `/proc/cpuinfo` `cpu family` mapped through table, or CPUID leaf `0x8000001E` on AMD | WMI `Win32_Processor` has no node size; use CPUID leaf 4 or a curated table |
| Voltage | missing | MSR via privileged helper, else hwmon `in*_input` | no user-mode MSR; WMI `Win32_Processor.VoltageCaps` only gives a capsule |
| Specification | missing | `/proc/cpuinfo` `model name` | registry `ProcessorNameString` |
| Family, Disp. Family | missing | CPUID leaf 1 EAX bits 8-11 and `0x80000001` EAX bits 20-27 | registry `Identifier` string, or CPUID |
| Model, Disp. Model | missing | CPUID leaf 1 EAX bits 4-7 and extended model bits 16-19 | same |
| Stepping | missing | CPUID leaf 1 EAX bits 0-3 | registry `Update Revision` or CPUID |
| Implementer, Variant, Part Number, Revision | missing | CPUID `0x40000000`-`0x40000005` on ARM64, else `/proc/cpuinfo` | ARM64 Windows: registry `ProcessorNameString` plus CPUID equivalent |
| Temp. | missing | hwmon `coretemp`, `k10temp`, `zenpower` with label matching | WMI `MSAcpi_ThermalZoneTemperature`, or vendor driver via `WinRing0`-class access |
| Instructions | missing | CPUID feature leaves, or `golang.org/x/sys/cpu` plus hand-rolled leaf reads | same CPUID reads |
| L1 Data, L1 Inst., Level 2, Level 3 (CPU tab) | missing | CPUID leaf `0x80000005`/`0x80000006` on AMD, leaf `0x04` on Intel, cross-checked against `GetLogicalProcessorInformationEx` | `GetLogicalProcessorInformationEx` |
| Cores | missing | `/sys/devices/system/cpu/cpu*/topology/core_id`, or `runtime.NumCPU` with topology walk | `GetLogicalProcessorInformationEx` relation `RelationProcessorCore` |
| Threads | missing | `runtime.NumCPU`, `/proc/cpuinfo` siblings | `GetLogicalProcessorInformationEx` relation `RelationProcessorCore` flag `LTP_PC_SMT`, or `runtime.NumCPU` |
| CPU usage | missing | `/proc/stat` delta | `GetSystemTimes` delta |
| Core Speed | missing | `/sys/devices/system/cpu/cpuN/cpufreq/scaling_cur_freq` | registry `~MHz`, plus `CallNtPowerInformation(ProcessorInformation)` |
| Multiplier | missing | compute from speed and base clock; base from `/sys/devices/system/cpu/cpu0/cpufreq/base_frequency` | registry `~MHz` over base clock |
| Bus Speed (BCLK) | missing | dmidecode Type 4 `External Clock`, else MSR `0xCE`, else `CPUX_BCLK` | WMI `Win32_Processor` has no BCLK; SMBIOS Type 4 `Current Speed` over max ratio |
| Multiple CPU types (P-core, E-core) | missing | CPUID leaf `0x1A` hybrid information on Intel, `sysfs` core type on Linux 5.16+ | `GetLogicalProcessorInformationEx` plus `EfficiencyClass` in that structure |

## Tab Caches

| CPU-X field | Status | Linux source | Windows source |
| --- | --- | --- | --- |
| Per-level size, instances, associativity, line size | missing | CPUID cache leaves, confirmed against `sysfs` `cache/index*/{size,coherency_line_size,ways_of_associativity,shared_cpu_list}` | `GetLogicalProcessorInformationEx` relation `RelationCache` |
| L4 | missing | CPUID leaf `0x04` with cache level 4 | same |
| Cache speed per level | missing | run a memory-level parallelism benchmark per level | same, portable Go code |
| Test selector and names | missing | constant list of test names, 30 in CPU-X | same |

## Tab Motherboard

| CPU-X field | Status | Linux source | Windows source |
| --- | --- | --- | --- |
| Board Manufacturer | missing | `/sys/devices/virtual/dmi/id/board_vendor` | WMI `Win32_BaseBoard.Manufacturer` |
| Board Model | missing | `board_name` | `Win32_BaseBoard.Product` |
| Board Revision | missing | `board_version` | `Win32_BaseBoard.Version` |
| BIOS Brand | missing | `bios_vendor` | WMI `Win32_BIOS.Manufacturer` |
| BIOS Version | missing | `bios_version` | `Win32_BIOS.SMBIOSBIOSVersion` |
| BIOS Date | missing | `bios_date` | `Win32_BIOS.ReleaseDate` |
| ROM Size | missing | dmidecode Type 0 `ROM Size` | `Win32_BIOS.RomSize` |
| EFI PK | missing | `efi-readvar -v PK` | no equivalent; skip on Windows |
| Chipset Vendor, Model | missing | `/sys/bus/pci/devices/*/class` match `0x060100` | WMI `Win32_PnPEntity` on the LPC bridge, or PCI device ID table |

## Tab Memory

| CPU-X field | Status | Linux source | Windows source |
| --- | --- | --- | --- |
| Per-stick Manufacturer | missing | dmidecode Type 17, else SMBIOS via `sysfs` | WMI `Win32_PhysicalMemory.Manufacturer` |
| Part Number | missing | same | `PartNumber` |
| Type, Type Detail | missing | same | `SMBIOSMemoryType`, `MemoryType` |
| Device Locator, Bank Locator | missing | same | `DeviceLocator`, `BankLabel` |
| Size | missing | same | `Capacity` |
| Rank | missing | same | `Attributes` bits, or SMBIOS Type 17 `Rank` |
| Speed | missing | same | `Speed`, `ConfiguredClockSpeed` |
| Voltage | missing | same | `ConfiguredVoltage`, `MinVoltage`, `MaxVoltage` |

## Tab System

| CPU-X field | Status | Linux source | Windows source |
| --- | --- | --- | --- |
| OS Name | **partial**, `/etc/os-release` `PRETTY_NAME` matches | none | `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProductName` |
| Kernel | **partial**, `runtime.GOOS` string only; CPU-X prints `Linux 6.8.0` | `uname` release, or `procsys` | `RtlGetVersion` build, or `GetVersionEx` shim |
| Hostname | **have**, `os.Hostname` | none | none |
| Uptime | missing | `/proc/uptime` | `GetTickCount64` |
| Memory Used, Buffers, Cached, Free | missing | `/proc/meminfo` | `GlobalMemoryStatusEx` |
| Swap used and total | missing | `/proc/meminfo` | `GlobalMemoryStatusEx` or `Win32_PageFileUsage` |

## Tab Graphics

| CPU-X field | Status | Linux source | Windows source |
| --- | --- | --- | --- |
| Card enumeration | missing | `/sys/class/drm/card*` or PCI scan on class `0x030000` | WMI `Win32_VideoController`, or DXGI `IDXGIFactory::EnumAdapters` |
| Vendor, Model | missing | PCI vendor and device IDs through `pci.ids` | WMI `Name`, `AdapterCompatibility` |
| Kernel Driver | missing | `readlink /sys/bus/pci/devices/*/driver` | not applicable; report the WDDM driver version instead |
| UMD Version | missing | `glxinfo`, Vulkan driver info, or OpenCL device info | `Win32_VideoController.DriverVersion` |
| Compute Unit | missing | OpenCL `CL_DEVICE_MAX_COMPUTE_UNITS` | same through OpenCL |
| Device ID | missing | PCI `vendor:device` | WMI `PNPDeviceID` |
| VBIOS Version | missing | `vbios_version` in sysfs, `nvidia-smi` | `Win32_VideoController.VideoBIOSVersion` |
| Interface (PCIe generation and width) | missing | `current_link_speed` and `current_link_width` | PCI config space needs a driver; use WMI `AdapterRAM` and link data from `Win32_VideoController` only |
| Temperature, Usage, Voltages, Power | missing | hwmon and vendor tools as CPU-X does | NVAPI or vendor SDK; no generic WMI source |
| Core Clock, Memory Clock | missing | hwmon `freq1_input`, `freq2_input`, `nvidia-smi` | same vendor SDKs |
| Memory Used | missing | `mem_info_vram_used` | `IDXGIAdapter3::QueryVideoMemoryInfo` |
| Resizable BAR | missing | compare VRAM size to BAR size in sysfs | `D3D12_FEATURE_D3D12_OPTIONS` or vendor API |
| Vulkan RT, OpenGL, Vulkan, OpenCL versions | missing | loader queries as CPU-X does | same loaders |
| Settings to disable the whole tab | missing | none | none |

## Tab Bench

| CPU-X field | Status | Source |
| --- | --- | --- |
| Slow and fast prime benchmark, score and state | missing | portable Go implementations of both loops |
| Threads parameter | missing | `runtime.NumCPU`, bounded |
| Duration parameter | missing | user input, bounded under 1440 minutes |
| Per-thread affinity | missing | `sched_setaffinity` on Linux; `SetThreadAffinityMask` on Windows |

## Tab About

| CPU-X field | Status | Source |
| --- | --- | --- |
| Version, author, site | missing | build-time constants |
| License and warranty text | missing | static text |
| Library version banner | missing | `--version` should print Go version and each optional dependency it found |

## Cross-cutting gaps

These are not fields. They change what the code can represent.

| Capability | CPU-X | whatchamacallit today | Consequence |
| --- | --- | --- | --- |
| Output modes | GTK, NCurses, dump | one styled table | no scripting surface and no TUI |
| Structured output | `--dump` prints every label | none | cannot diff two machines or feed a report |
| Field model | name plus preformatted string | `any` rendered with `%v` | no place to hang units, translations, or per-field fallback |
| Field error handling | per-field fallback chain | whole command aborts on the first error | one failing read blanks nothing today because there is so little data; with 120 fields that is unusable |
| Privileged reads | Polkit daemon with seven commands | none | MSR, PCI, and DMI fields are unreachable without root |
| Multi-instance data | vectors of CPU types, sticks, cards | single struct | cannot represent hybrid CPUs or two DIMMs |
| Selection | `--type`, `--core`, `--stick`, `--gpu` | none | no way to inspect a specific core or card |
| Units | one central formatter with SI and binary prefixes, four temperature units | none | every new field would invent its own formatting |
| Localization | 45 languages through gettext | none | out of scope for parity unless stated |
| Configuration | GSettings plus environment variables | none | no way to force a fallback or pin a bus clock |
| Tests | golden driver-output fixtures plus a CI run that fails on empty fields | unit tests only | parity cannot be measured |
| Logging | four levels to stderr and a log file | none | field failures would be silent |

## Windows-specific reality check

Three CPU-X behaviors have no clean Windows equivalent and need an explicit decision rather than a guessed implementation.

**MSR reads.** CPU-X gets voltage, temperature, BCLK, and min/max multiplier from MSRs through its root daemon. Windows blocks `rdmsr` from user mode. The closest replacements are `MSAcpi_ThermalZoneTemperature` for package temperature, `CallNtPowerInformation` for frequency, and vendor libraries for voltage. Some fields will stay empty on Windows unless we ship a signed kernel driver, which is out of scope.

**PCI config space.** CPU-X reads PCI through libpci on Linux. Windows needs `SetupDi` enumeration, which gives device IDs and BARs but not configuration space. Link width and speed come from WMI or vendor APIs per adapter, not from a general scan.

**SMBus and SPD.** CPU-Z reads the SPD EEPROM through a signed driver. On Linux we can do the same with `i2c-dev` and root. On Windows it needs a driver. SPD is not part of CPU-X parity, so this only blocks the CPU-Z delta, and the plan keeps that dependency isolated in one interface.
