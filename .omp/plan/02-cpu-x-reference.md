# CPU-X 5.4.1 reference

CPU-X is the specification this project must match. This page lists every field it exposes, the source behind each field, and the fallback path when the source fails. All references are to the tree at `bef2c44` (v5.4.1).

## Shape of the program

The data model is one `Data` struct in `src/data.hpp:34-465` with eight tabs, each a `Tab`, each holding `Frame`s of `Label`s. `Label` is exactly a name and a string value (`src/data.hpp:88-95`). Formatting happens where a value is written, so every number reaches the UI already turned into a display string. That is the single most important structural fact to copy: a Go model that stores typed values and formats at render time will diverge from CPU-X on every rounding decision.

`Data` also carries `socket_fd` for the daemon and `reload` for the GTK restart path (`src/data.hpp:97-99`).

Tabs, in order: CPU, Caches, Motherboard, Memory, System, Graphics, Bench, About. `src/options.hpp:54-64` fixes that index order, and `src/ui/ncurses.cpp:628-638` dispatches on it.

## CPU tab

Built from libcpuid (`call_libcpuid_static`, `src/core/libcpuid.cpp:49`) plus MSR reads through the daemon.

| Frame | Label | Source | Notes |
| --- | --- | --- | --- |
| Clocks | Core Speed | `cpu_clock()` via `call_libcpuid_dynamic`; fallback `scaling_cur_freq` | `%4i MHz` |
| Clocks | Multiplier | computed `cpu_freq / bus_freq` | `x 39.75 (22.00-40.00)` when min and max are known |
| Clocks | Bus Speed | libcpuid BCLK, dmidecode FSB, MSR `INFO_BCLK`, or `CPUX_BCLK` | `%.2f MHz` |
| Clocks | Usage | `/proc/stat` delta | `%6.2f %%` |
| Processor | Vendor | libcpuid vendor enum to string table | 29 vendors, `src/core/libcpuid.cpp:59-90` |
| Processor | Code Name | `cpu_id->cpu_codename` | |
| Processor | Package | dmidecode CPU package, else socket database | `src/core/databases.h` |
| Processor | Technology | `cpu_id->technology_node` | e.g. `12 nm` |
| Processor | Voltage | MSR `INFO_VOLTAGE`, else hwmon | `%.3f V` |
| Processor | Specification | `cpu_id->brand_str`, trimmed | |
| Processor | Family, Disp. Family, Model, Disp. Model, Stepping | x86 CPUID fields | hex by default, decimal with `--cpuid-decimal` |
| Processor | Implementer, Variant, Part Number, Revision | ARM CPUID fields | same slot as the x86 quad |
| Processor | Temp. | MSR, else hwmon `coretemp`/`k8temp`/`k10temp`/`zenpower`, else `vcgencmd` | unit follows `--temp-unit` |
| Processor | Instructions | feature table rendered as `MMX (+), SSE, SSE2, …`, prefixed `HT` or `SMT` when threads exceed cores | `src/core/libcpuid.cpp:92-154` |
| Caches (CPU tab) | L1 Data, L1 Inst., Level 2, Level 3 | libcpuid cache fields | `8 x 32 KB, 8-way` |
| Count | Cores, Threads | `num_cores`, `num_logical_cpus` | |

Multi-core-type handling is first class. libcpuid returns up to N CPU types with a purpose (general, performance, efficiency, low-power efficiency), and CPU-X creates one metaframe per type, labelled `#0 performance`, then lets `--type` select which one the UI shows (`src/data.cpp:196-210`). Intel hybrid parts depend on this. A single flat CPU struct cannot represent them.

## Caches tab

Two things: per-level descriptors and measured cache bandwidth.

The descriptors reuse the libcpuid cache fields but carry more detail per level: `%s associative, %d-%s line size` (`src/data.cpp:383-393`). L4 exists on this tab only, because the CPU tab has no L4 label.

Speed comes from the embedded `bandwidth` benchmark. It runs 30 named tests (`src/core/bandwidth/libbandwidth.h:37-78`), covering sequential and random reads, writes, reads with non-temporal hints, and copies at 64/128/256/512-bit widths. Each measured cache level gets a `%.2f MB/s` value. Tests run in a detached thread so the UI does not block, and the selected test is a CLI option and a GSettings key. The name list also feeds the Test frame, where unavailable instructions are marked `(unavailable)`.

## Motherboard tab

| Frame | Label | Source |
| --- | --- | --- |
| Motherboard | Manufacturer, Model, Revision | dmidecode Type 2, else `/sys/devices/virtual/dmi/id/board_{vendor,name,version}` |
| BIOS | Brand, Version, Date | dmidecode Type 0, else `bios_{vendor,version,date}` |
| BIOS | ROM Size | dmidecode Type 0 ROM size, rendered with a unit |
| BIOS | EFI PK | `efi-readvar -v PK`, subject and issuer |
| Chipset | Vendor, Model | libpci, the device whose class is `PCI_CLASS_BRIDGE_ISA` |

The fallback chain matters on Linux: dmidecode needs root, sysfs DMI does not but exposes less, and if `/sys/devices/virtual/dmi/id` is not a directory the tab is hidden entirely (`src/core/core.cpp:200-230`).

## Memory tab

One frame per DIMM, straight from dmidecode Type 17 (`src/core/dmidecode/libdmidecode.cpp:43-135`).

Labels: Manufacturer, Part Number, Type, Type Detail, Device Locator, Bank Locator, Size, Rank, Speed, Voltage. Speed renders as `3200 MT/s (configured) / 3200 MT/s (max)`. Voltage renders as `1.200 V (min) / 1.200 V (configured) / 1.200 V (max)`. Empty dmidecode strings are skipped rather than shown blank.

CPU-X has no SPD tab and no memory controller tab. It reports what the firmware declares, not what is wired. This is the largest functional difference from CPU-Z and it is called out in [05-gap-cpuz.md](05-gap-cpuz.md).

## System tab

| Frame | Label | Source |
| --- | --- | --- |
| Operating System | Name | `PRETTY_NAME` from `/etc/os-release` |
| Operating System | Kernel | `uname` sysname and release |
| Operating System | Hostname | `uname` nodename, replaced with `sensitive data` in issue mode |
| Operating System | Uptime | libproc2 `procps_uptime`, else libprocps `uptime`, else libstatgrab |
| Memory | Used, Buffers, Cached, Free | libproc2 `meminfo`, each `X.XX GiB / Y.YY GiB` |
| Memory | Swap | used over total |

Binary prefix is chosen once from total memory and reused for every row, so the digits line up (`src/core/libsystem.cpp:116-147`).

## Graphics tab

One frame per PCI display-class device, up to whatever libpci finds.

Labels: Vendor, Driver, UMD Version, Model, Compute Unit, Device ID, VBIOS Version, Interface, Temperature, Usage, Core Voltage, Power Avg, Core Clock, Memory Clock, Memory Used, Resizable BAR, Vulkan RT, OpenGL Version, Vulkan Version, OpenCL Version (`src/data.hpp:329-384`).

Sources split by kernel driver, and each driver supplies a different subset:

| Driver | Read paths |
| --- | --- |
| `amdgpu` | `vbios_version`, `gpu_busy_percent`, `hwmon/in0_input`, `power1_input`, `hwmon/freq1_input`, `hwmon/freq2_input`, `mem_info_vram_used`, `mem_info_vram_total` |
| `radeon` | hwmon temperature, `radeon_pm_info` through awk for clocks and voltage |
| `i915` | `gt_cur_freq_mhz` only |
| `nvidia` | `nvidia-smi --query-gpu=` for VBIOS, temperature, utilization, power, clocks, memory |
| `nouveau` | hwmon temperature, `pstate` through awk for clocks |
| `vfio-pci` | nothing, card reported as inactive |

Interface comes from `pp_dpm_pcie` or `{current,max}_link_{speed,width}`, mapped to `Gen3x16`. Resizable BAR is inferred by comparing the VRAM size to the BAR size. Compute Unit comes from OpenCL `CL_DEVICE_MAX_COMPUTE_UNITS`, labelled `CU` or `WGP` for AMD and `EU` for Intel. API versions come from separate EGL, Vulkan, and OpenCL probes that run in short-lived child processes, because those libraries can hang or crash on a broken driver (`src/core/libpci.cpp:241-386`).

## Bench tab

Two prime-counting benchmarks, slow and fast, each reporting a count and a state. Parameters are thread count (bounded by `hardware_concurrency`) and duration in minutes (bounded under 1440). Threads are pinned one per logical CPU with `pthread_setaffinity_np`. The timer thread reports remaining time in hours, minutes, or seconds.

There is no benchmark for GPU, memory, or disk, and no score submission.

## About tab

Version, author, website, copyright line, license name, and a warranty disclaimer. Nothing machine-readable.

## CLI surface

`src/main.cpp:60-90` defines the whole surface. Every option is toggled by a build feature, so `--help` output differs per build.

| Short | Long | Argument | Meaning |
| --- | --- | --- | --- |
| `-G` | `--gtk` | | GTK GUI, the default when `DISPLAY` or `WAYLAND_DISPLAY` is set |
| `-N` | `--ncurses` | | TUI |
| `-D` | `--dump` | | print the whole data model and exit |
| `-M` | `--dmidecode` | | run the embedded dmidecode and exit, forwarding arguments |
| `-B` | `--bandwidth` | | run the embedded bandwidth tool and exit, forwarding arguments |
| `-u` | `--temp-unit` | c/f/k/r | temperature unit |
| `-r` | `--refresh` | seconds | refresh interval |
| `-t` | `--tab` | index | default tab |
| `-p` | `--type` | index | CPU core type |
| `-c` | `--core` | index | CPU core, also sets affinity |
| `-b` | `--cachetest` | index | cache bandwidth test |
| `-s` | `--stick` | index | memory stick |
| `-g` | `--gpu` | index | graphics card |
| `-d` | `--daemon` | | start and connect to the daemon |
| `-v` | `--verbose` | | verbose log |
| `-h` | `--help` | | |
| `-V` | `--version` | | full version banner with library versions |
| | `--cpuid-decimal` | | decimal CPUID values |
| | `--nocolor` | | disable ANSI |
| | `--debug` | | debug log |
| | `--issue-fmt` | | write diagnostics to `/tmp/cpu-x.log` for a bug report |
| | `--keymap` | a/e/i/v | TUI key mapping |

Environment variables (`src/main.cpp:92-99`): `CPUX_ARGS` prepends default arguments, `CPUX_BCLK` forces the bus clock, `CPUX_FORCE_CPU_FALLBACK` forces `temp`, `volt`, `freq`, or `mult` through the fallback path, and `CPUX_CPUID_RAW` reads CPUID dumps from a file for offline testing.

Exit code is 1 on any Cobra-level failure, and `os.Exit(1)` in `Execute` is the only nonzero path in the current Go code.

## Cache speed and privileged reads

The daemon is a Unix socket server, started when CPU-X runs as root or when `--daemon` is passed, escalated through Polkit. It handles seven commands (`src/daemon/daemon.h:60-68`): three libcpuid MSR reads, one dmidecode run, a PCI device access check, a `/sys/kernel/debug/dri` access check, and a kernel module load.

Every privileged field on Linux has a documented non-root fallback. CPU-X is explicit that the fallback produces fewer fields, and the GTK UI shows an info bar offering to start the daemon.

## Settings and localization

GTK settings live in a GSettings schema with twelve keys: temperature unit, refresh time, theme, default tab, core type, CPU core, cache test, memory stick, active card, CPUID decimal, always-start-daemon (`data/io.github.thetumultuousunicornofdarkness.cpu-x.gschema.xml`). The TUI has no settings persistence.

Localization covers 45 `.po` files. Every user-visible string, including label names, passes through gettext. Labels are translated at construction, which is why `Data` is instantiated after `set_locale`.

## Test harness

Tests are shell scripts, not a C++ framework. `tests/awk/test_regex.sh` feeds nine real driver outputs (`nvidia-settings`, `aticonfig`, `pp_dpm_sclk`, `radeon_pm_info`, and others) through the exact awk expressions the code uses and diffs the result against `tests/awk/results`. `tests/grep/test_regex.sh` does the same for the nouveau `pstate` parsing. CI then runs `CPUX_BCLK=100 cpu-x --issue-fmt` and dumps the log, so a crash or an empty field fails the build.

That harness is the parity model to copy: pin the parsing expressions against captured driver output instead of mocking the driver.
