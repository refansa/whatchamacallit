# Gap: CPU-X versus CPU-Z

CPU-X is not a port of CPU-Z; it covers a different center of gravity. This page records the difference so a tool built for CPU-X parity keeps a door open for the CPU-Z features people ask for. It also marks which differences are reachable on Linux and Windows without a kernel driver.

## Side-by-side by area

| Area | CPU-Z | CPU-X | Reachable on Linux | Reachable on Windows |
| --- | --- | --- | --- | --- |
| CPU identity | name, codename, package, spec, family, model, stepping, revision name, microcode | same minus revision name and microcode | yes, CPUID plus a table | yes, CPUID plus a table |
| CPU topology | per-core clocks, per-core temps, per-CCD temps, per-core power, core max ratios | one selected core, one package temperature | yes, per-core MSRs and sysfs | clocks yes, power and temps need vendor APIs |
| CPU power limits | TDP, Tjmax, PPT, TDC, EDC current and fused | none | yes, MSR and SMU | partial, WMI and vendor |
| P-states | FID/VID table, PStateReg dump | min and max multiplier only | yes, MSR | no user-mode path |
| Cache | size, associativity, line size, descriptor table per level | same plus measured bandwidth | yes | yes |
| Memory controller | type, size, channel count, DRAM frequency and ratio, CL, tRCD, tRP, tRAS, tRC, CR, uncore | none of the timing block | yes, AMD SMN and Intel MCHBAR through `/dev/mem` or MSR | no, needs a driver |
| SPD EEPROM | full module contents, JEDEC and XMP and EXPO profile tables, serial, date, hex dump | none | yes, `i2c-dev` with root | no, needs a driver |
| Mainboard | board, BIOS, chipset, graphic interface, SMBIOS version | board, BIOS, chipset | yes, sysfs and dmidecode | yes, WMI |
| DMI | every SMBIOS type in the report panel | only board and BIOS fields | yes, `go-smbios` equivalent over `/sys/firmware/dmi/tables` | yes, `GetSystemFirmwareTable` |
| GPU | name, codename, clocks, memory, driver, link, monitor EDIDs | name, driver, clocks, temps, power, usage, API versions | yes | partial, vendor APIs |
| Monitors | EDID fields | none | yes, `/sys/class/drm/card*/edid` | yes, `EnumDisplayDevices` and `SetupDi` |
| Timers | ACPI, HPET, QPC, RTC drift | none | yes, `clock_gettime` comparison and `/dev/rtc` | yes, `QueryPerformanceCounter` and `GetSystemTimeAsFileTime` |
| Storage | every drive, bus type, rotation, volumes, controller, link speed | none | yes, `/sys/block` and `smartctl` | yes, `Win32_DiskDrive` and `MSFT_PhysicalDisk` |
| USB | device list with class and IDs | none | yes, `/sys/bus/usb/devices` | yes, `Win32_USBControllerDevice` |
| Benchmark | single and multi-thread score with comparison | prime benchmark, two modes | yes | yes |
| Stress test | dedicated loop | none | yes | yes |
| Validation | online signed snapshot | none | server-side, out of scope | out of scope |
| Report export | TXT and HTML from the UI | dump to stdout | yes | yes |
| System | Windows version, DirectX, install date | distro, kernel, uptime, memory breakdown | yes | yes |
| Settings | ini with per-subsystem disable | GSettings | yes | yes |

## The five fields people actually miss

Ordered by how often each appears in support threads and forum comparisons.

**Memory timings.** Users open CPU-Z to confirm that XMP or EXPO actually applied. CPU-X cannot answer that. Linux can read the same values from the memory controller through MSR or MMIO on both vendors, and the registers are documented in the PPR for AMD and the MCHBAR map for Intel. This is the highest-value gap and the hardest to implement safely.

**SPD contents.** The module EEPROM is authoritative for what the stick claims to support, including the JEDEC table and the overclock profile. On Linux `i2c-dev` plus the SMBus address gives the raw bytes. Parsing DDR4 and DDR5 SPD differs enough that they need separate decoders.

**Per-core clocks and temperatures.** CPU-X shows one core. Reading all cores on Linux is straightforward for frequency through sysfs and for temperature through hwmon. On Windows frequency is available per processor through `CallNtPowerInformation`, and temperature is not available per core at all without a driver.

**Microcode and P-states.** One MSR each. Both matter to the overclocking audience, neither is visible in CPU-X.

**Monitors and EDID.** Cheap to add, useful for the “which panel did I actually get” question, and completely absent from CPU-X.

## Where CPU-X leads

Not every difference should be closed in CPU-Z’s direction, and three CPU-X features are worth keeping regardless of CPU-Z:

- cache bandwidth measurement, which no CPU-Z tab offers
- live GPU temperature, usage, and power, which CPU-Z leaves to GPU-Z
- OpenGL, Vulkan, and OpenCL version reporting, which CPU-Z does not do

A tool that combines the CPU-X cache and GPU monitoring with the CPU-Z SPD and timing depth would beat both. The plan keeps those two feature groups in separate packages so each can land on its own schedule.

## Architectural consequence

Two design constraints fall out of this comparison and are carried into [06-architecture.md](06-architecture.md):

1. Every field must be able to say “not available on this OS” without removing the field. CPU-Z does this implicitly by omitting rows; CPU-X does it by leaving the value empty. An empty row looks like a bug, so the model needs an explicit unknown state.
2. Every privileged source must sit behind one interface with a Linux implementation and a Windows implementation, because half the CPU-Z delta and a third of the CPU-X fields need elevated reads on Linux and a driver on Windows.

The remaining CPU-Z-only items, validation and the online database, are server products. They stay out of scope permanently.
