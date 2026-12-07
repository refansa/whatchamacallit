# CPU-Z 3.02.1 reference

CPU-Z is closed source, so this page reconstructs its field set from the official guide, the product page, and four real reports. It matters for two reasons: CPU-X was written as a Linux answer to CPU-Z, and the places where they differ are the places where a new tool can justify itself.

## Tabs

Eight, matching CPU-X’s count but not its grouping:

| Tab | Content |
| --- | --- |
| CPU | processor identity, specification, package, two cache lines, core speed, multiplier, bus speed, cores, threads |
| Caches | per-level size, associativity, line size, plus a descriptor table |
| Mainboard | board, BIOS, chipset, graphic interface |
| Memory | type, size, channels, DRAM frequency, the full primary and secondary timing set |
| SPD | per-module contents of the SPD EEPROM for every slot, occupied or not |
| Graphics | adapter name, code name, clocks, memory type and size, driver version |
| Bench | single- and multi-thread benchmark plus a stress test |
| About | version, Windows version, DirectX version, report export |

The 3.x UI also carries a Tools menu with Timers, Clocks, Save Report as TXT/HTML, Save BIOS, Save VBIOS, Driver Update, and Validation. Those are UI-level verbs, not tabs.

## Report structure

Text and HTML reports are the richest source. Both are generated from the same model. Text sections, in order, from the 2.15 report:

```text
Binaries, Processors, APICs, Timers, Processors Information, Thread dumps,
BIOS, Chipset, Memory SPD, Monitoring, LPCIO, Hardware Monitors,
PCI Devices, DMI, Storage, USB Devices, Graphics, Graphic APIs,
Display Adapters, AI Devices, NPU Devices, Software, Register Spaces
```

That is six times the data CPU-X prints. Nine of those sections have no CPU-X equivalent at all: Timers, APICs, Thread dumps, LPCIO, Hardware Monitors, Storage, USB Devices, Monitors, and Software.

## CPU tab depth

The report’s `Processors Information` block shows what the GUI condenses:

| Field | Example | CPU-X equivalent |
| --- | --- | --- |
| Name | `AMD Ryzen 7 2700X` | yes |
| Codename | `Pinnacle Ridge` | yes |
| Specification | `AMD Ryzen 7 2700X Eight-Core Processor` | yes |
| Package | `Socket AM4 (1331)` | yes, via database fallback |
| CPUID | `F.8.2` | family/model/stepping, split into five fields |
| Extended CPUID | `17.8` | display family and model |
| Core Stepping | `PiR-B2` | no; CPU-X only has the numeric stepping |
| Technology | `12 nm` | yes |
| TDP Limit | `105.0 Watts` | no |
| Tjmax | `85.0 C` | no |
| Core Speed | `3971.7 MHz` | yes |
| Multiplier x Bus Speed | `39.75 x 99.9 MHz` | yes, as separate rows |
| Base frequency (cores, mem.) | | no, one base clock only |
| Instructions sets | `MMX (+), SSE, …, AVX2, FMA3, SHA` | yes, nearly the same list |
| Microcode Revision | `0x800820D` | no |
| L1, L2, L3 cache | `8 x 32 KB (8-way, 64-byte line)` | yes |
| Max CPUID level, Max CPUID ext level | | no |
| FID/VID Control, P-States, PStateReg | | no |
| SMU Version, TDP/TJMAX, TCTL Offset | | no |
| Temperature per core, per CCD, per L3 | | no, one package temperature |
| Voltage per rail | | no, one VID |
| Power per package, per core | | no |
| Clock Speed per core and per BCLK | | no, one core |
| Core max ratio per core | | no |

Two structural differences carry more weight than any single field. CPU-Z reports per-core clocks, temperatures, and power for every logical core in one view. CPU-X picks one core and shows one value, with `--core` to switch. And CPU-Z reports the whole P-state and SMU voltage plane set, which is what reviewers use to detect silicon binning.

`Thread dumps` gives every CPUID leaf and every relevant MSR for every thread. That is a debugging artifact with no consumer UI. CPU-X’s `--issue-fmt` covers the same need differently.

## Mainboard and Chipset

CPU-Z splits into two report sections but one tab.

`BIOS`: UEFI yes/no, BIOS date, and a vendor-specific block such as `AMD AGESA ComboAM4v2PI 1.2.0.Ca`.

`Chipset`: Northbridge with revision, Southbridge with revision, bus specification, graphic interface with generation, PCI-E link width and speed each with a max, memory type, memory size, channel width, current memory frequency with ratio, maximum memory frequency, CL, tRCD, tRP, tRAS, tRC, command rate, and uncore frequency.

CPU-X has board and BIOS, plus a two-line chipset. The entire timing block lives only under CPU-Z’s Memory tab, and CPU-X does not read it at all except through dmidecode’s declared values.

## Memory and SPD

`Chipset` in the report carries the live memory controller state. `Memory SPD` carries the module EEPROM.

Per DIMM, CPU-Z reports SMBus address, memory type, module format, module manufacturer and its JEDEC ID, SDRAM manufacturer and its JEDEC ID, size, max bandwidth, max JEDEC speed, part number, serial number, manufacturing date, number of banks, data width, correction type, nominal voltage, temperature limit, EPP/XMP/AMP/EXPO presence with revision, the full JEDEC timing table as one row per profile, the same for XMP and EXPO, and a hex dump of all 512 or 1024 SPD bytes.

CPU-X has ten dmidecode fields per stick and no notion of a profile. The JEDEC and XMP tables are what people actually open CPU-Z for when checking whether a kit runs at its rated speed.

## Graphics

CPU-Z’s Graphics tab is thinner than CPU-X’s. Report fields: adapter name, board manufacturer, codename, power limit current/default/max, thermal limits, core count, execution units, technology, memory type, memory size, memory bus width, current link width and speed, PCI device coordinates, driver version, WDDM model, and per-adapter Win32_VideoController values. Monitors get their own section with model, ID, serial, manufacture date, diagonal size, max resolution and refresh, horizontal and vertical frequency range, max pixel clock, gamma, and video input.

CPU-X carries twenty labels per card including live temperature, usage, voltage, power, and clocks, which CPU-Z does not show in the tab at all on Windows. CPU-X is stronger on live GPU monitoring and CPU-Z is stronger on monitor and display metadata.

## What CPU-Z has that CPU-X does not

The delta that matters for product decisions:

| Area | CPU-Z capability | Why CPU-X cannot match it on Linux |
| --- | --- | --- |
| SPD EEPROM | full module EEPROM including timings tables and XMP/EXPO profiles | needs SMBus access through the chipset; possible with `i2c-dev` and root, not implemented |
| Memory timings | live CL, tRCD, tRP, tRAS, tRC, CR, uncore | needs memory controller registers, possible on AMD through SMN and on Intel through MCHBAR; not implemented |
| Per-core everything | clocks, temps, power per core, per CCD | CPU-X samples one core by design |
| P-states | FID/VID table plus raw PStateReg | needs MSR access, which CPU-X has, but it only reads min/max multiplier |
| Microcode revision | per socket | one MSR read, not implemented |
| Timers | ACPI, HPET, QPC, RTC drift check | Windows API; on Linux the equivalent is `clock_gettime` comparison, not implemented |
| DMI panel | all SMBIOS types in the report, board and enclosure in the UI | CPU-X parses only what dmidecode already exposes for its three frames |
| Storage | every drive with bus type, rotation, features, controller, link speed, volumes | out of CPU-Z’s stated scope and out of CPU-X’s; listed for completeness |
| USB devices | device tree with class, vendor, product | not implemented |
| Monitors | EDID-derived panel data | not implemented |
| Report export | TXT and HTML from the UI | CPU-X has `--dump` only |
| Validation | submit a signed snapshot to an online database | server-side feature, out of reach |
| Stress test | separate from benchmark | CPU-X has benchmark only |
| GPU bench | not in CPU-Z | CPU-X does not have it either |

## What CPU-X has that CPU-Z does not

The reverse delta, which is the argument for building this project at all:

- cache bandwidth measurement by memory-level parallelism test
- live GPU monitoring through sysfs and vendor tools
- explicit OpenGL, Vulkan, and OpenCL version detection
- Resizable BAR and Vulkan ray tracing flags
- a raw dump mode that a script can consume
- Free and open source, so the data sources are auditable
- embedded dmidecode and bandwidth tools callable as subcommands
- native Linux and TUI operation

## Version and UI facts worth pinning

Latest release is 3.02.1, dated 2026-12-05 in the change history. UI is Win32, no theming. Configuration is `cpuz.ini` next to the binary with ten documented keys that can disable sensor, DMI, PCI, SMBus, and display subsystems one at a time, plus a max PCI bus to scan, which is the documented workaround for firmware that hangs during PCI enumeration. Application parameters are `-txt=report`, `-html=report`, `-core=id`, and `-console`. Function keys F5, F6, F7, and F9 save a screenshot, copy the current page, save the validation file, and toggle the clock computation method.

That ini surface is the model for how a Go tool should degrade: one switch per subsystem, all on by default, and every switch documented.
