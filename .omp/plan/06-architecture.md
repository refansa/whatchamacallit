# Architecture for parity

The current tree cannot represent CPU-X’s data. One `SystemInfo` struct holds eleven fields, every value is a string or a bool, and there is no place for a second DIMM or a second graphics card. This page defines the package layout that carries the CPU-X model, the interfaces that both OS implementations satisfy, and the permission boundary.

## Design constraints

Four constraints drive the layout, and each comes from a fact established earlier in this plan.

**Fields must be formatable per target.** CPU-X stores `Label` as a name and a preformatted string. That is why its units, rounding, and translations stay consistent. Go should keep typed values in the collector and format once at render time, but every formatting rule needs one home.

**Fields must be able to fail alone.** With 120 fields, a single read failure cannot abort the command. Each collector returns a value plus a status, and the renderer has three states to show: value, unknown, and not-applicable-on-this-OS.

**Privileged reads need one seam.** MSR, PCI config space, DMI, and SMBus need root on Linux and a driver on Windows. Everything privileged goes behind one interface, so the unprivileged path is testable and the Windows build has a single place to degrade.

**Parsing must be testable without hardware.** CPU-X pins its awk and grep expressions against captured driver output. The Go equivalent is a parser per source that takes an `io.Reader` and returns typed values, with the real file read in a thin wrapper.

## Package layout

```text
main.go
cmd/
  root.go                       cobra root, global flags
  system/info/info.go           keep, rewired to the new model
  cpu/cpu.go                    new, mirrors the CPU tab
  caches/caches.go              new
  motherboard/motherboard.go    new
  memory/memory.go              new
  graphics/graphics.go          new
  bench/bench.go                new
  report/report.go              new, --dump, --json, --html
internal/
  model/                        Data, Tab, Frame, Label equivalents
  format/                       units, prefixes, temperature, CPUID hex
  render/                       table, tree, json, html
  collect/                      collectors that fill the model from a source
  privilege/                    the privileged-read interface
pkg/
  sysinfo/                      OS, kernel, hostname, uptime, memory
  cpuid/                        vendor, family, caches, features, topology
  dmi/                          SMBIOS table parsing
  pci/                          PCI enumeration and device names
  memory/                       DIMMs, controller timings, SPD
  gpu/                          adapters, hwmon, vendor tools, API versions
  hwmon/                        sensor discovery and label matching
  bench/                        prime benchmark and stress loop
  strings/                      keep
```

Each per-tab command renders only its own tab through the table renderer and runs the collectors that back it. `system info` is the System tab command and also carries the User frame, which is CPU-Z's session block rather than a CPU-X tab, so it keeps the System and User collectors. `report` and `tui` render the whole model and consume the `collect.All()` registry rather than assembling their own lists, and each new tab collector also registers its tab in the TUI refresh mapping. The first item of each tab adds its command: `CPU-01` adds `cpu`, `CAC-01` adds `caches`, `MB-01` adds `motherboard`, `MEM-01` adds `memory`, `GPU-01` adds `graphics`, and `BEN-01` adds `bench`.

The split follows one rule: a package reads one source and exposes typed data. `internal/model` never reads anything. `internal/render` never reads anything. Commands wire a model to a renderer.

## The model

CPU-X’s four-level hierarchy maps directly, with one addition.

```go
type Value struct {
	Text   string
	State  State
}

type State uint8

const (
	StateKnown State = iota
	StateUnknown
	StateUnavailable
)
```

```go
type Label struct {
	Name  string
	Value Value
}

type Frame struct {
	Name   string
	Labels []Label
}

type Tab struct {
	Name   string
	Frames []Frame
}

type Data struct {
	Tabs []Tab
}
```

`StateUnavailable` means this OS cannot provide the field at all, and the renderer prints a dash. `StateUnknown` means the source failed at runtime, and the renderer prints nothing but records the error. Keeping them apart stops a Windows build from looking broken for fields Windows never had.

Multi-instance tabs hold a slice of frames rather than one frame. A CPU tab is one frame per core type; a memory tab is one frame per stick; a graphics tab is one frame per card. This mirrors `Data::Memory::sticks`, `Data::Graphics::cards`, and `Data::Cpu::cpu_types` and keeps the renderer uniform.

## Collector interface

One interface per domain, with a Linux and a Windows implementation selected by build tag.

```go
type Collector interface {
	Name() string
	Fill(ctx context.Context, d *model.Data) error
}
```

A command builds the ordered list of collectors for its tab, runs them, and renders. Each collector writes into the model and reports a per-field error through `Value.State`, so a collector returning an error still leaves the fields it did fill intact.

Privileged work goes through one interface:

```go
type Privileged interface {
	ReadMSR(cpu int, msr uint32) (uint64, error)
	ReadPCI(bus, device, function int, offset int, size int) ([]byte, error)
	ReadSMBus(bus, addr int, register int, size int) ([]byte, error)
	Available() bool
}
```

Linux implements it by connecting to a small root helper, launched with Polkit exactly as CPU-X does. Windows implements it by returning a stub whose methods fail with a typed “not supported” error, and who call `Available` skip those collectors. That is the only place platform capability is checked, and it makes the Windows build honest instead of silently wrong.

## Data sources per OS

The gap analysis already named a source per field. This is the consolidated table the collectors read.

| Domain | Linux | Windows |
| --- | --- | --- |
| CPU identity | CPUID via `x/sys/cpu` plus hand-written leaf reads, `/proc/cpuinfo` | CPUID, registry `CentralProcessor\0` |
| CPU topology | sysfs `topology`, `/proc/cpuinfo` | `GetLogicalProcessorInformationEx` |
| CPU clocks | sysfs `cpufreq` | registry `~MHz`, `CallNtPowerInformation` |
| CPU temperature and voltage | hwmon with label matching | WMI thermal zone, vendor SDK |
| Cache | CPUID cache leaves, sysfs `cache/index*` | `GetLogicalProcessorInformationEx` |
| DMI | `/sys/firmware/dmi/tables/{DMI,smbios_entry_point}` | `GetSystemFirmwareTable('RSMB')` |
| PCI | sysfs `/sys/bus/pci/devices`, plus a `pci.ids` copy for names | `SetupDi` enumeration |
| Memory modules | DMI Type 17, sysfs DMI strings | `Win32_PhysicalMemory` |
| Memory timings | MSR and MMIO on the memory controller | not available without a driver |
| SPD | `i2c-dev` with root | not available without a driver |
| GPU | sysfs DRM and hwmon, `nvidia-smi` | WMI `Win32_VideoController`, DXGI |
| OS | `/etc/os-release`, `uname` | registry `CurrentVersion` |
| Memory usage | `/proc/meminfo` | `GlobalMemoryStatusEx` |
| Uptime | `/proc/uptime` | `GetTickCount64` |
| Benchmark | pure Go, per-thread affinity | pure Go, `SetThreadAffinityMask` |

Two entries say “not available without a driver” instead of inventing a source. That is deliberate: vendored driver code is a maintenance and signing liability, and CPU-X parity does not need either field.

## Rendering

Four renderers over the same model, which is what CPU-X has and CPU-Z lacks.

| Renderer | Purpose | Format |
| --- | --- | --- |
| table | the `system info` output | ANSI or plain |
| tree | `--dump`, same shape as CPU-X | indented text |
| json | machine-readable, for scripts and tests | one object per tab |
| html | static report, the CPU-Z export feature | one file, no scripts |

One package holds all four. `render.Table` is both the drawing (ANSI, alignment, symbols) and the mapping from `model.Data`; `render.NewTable` builds it. An earlier draft split the drawing into `internal/display`, which left a package with one caller on each side, so the two were folded together. See [10-decisions.md](10-decisions.md).

## Migration order

The tree moves in four passes, each of which leaves a working binary.

1. Add `internal/model`, `internal/format`, and `internal/render`. Rewire `system info` to fill a model and print through `render.NewTable`. Tests stay green because output does not change.
2. Add `pkg/sysinfo` collectors for kernel, uptime, and memory. The System tab becomes real.
3. Add `pkg/cpuid`, `pkg/dmi`, and `pkg/pci`. CPU, Caches, Motherboard, and Memory tabs follow. This is the bulk of the work.
4. Add `pkg/gpu`, `pkg/bench`, the TUI, the report formats, and the privileged helper.

## Naming and conventions to carry over

The repo enforces the MIT header through `task addlicense-check`, so new files get the header. This repository forbids Go comments beyond that header, so intent lives in names and small functions. Commands use `RunE` and return errors rather than exiting. The `pkg/strings` padding helpers stay; the `render` package is the only place that formats as a table.

One convention should change. The current code returns `*SystemInfo` and errors through out-params by aborts. The model above replaces that with fill-in-place plus per-field state, so a partial result is a normal result. Keeping both patterns would mean two error styles in one small repo.
