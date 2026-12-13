# BUG-01: Choose Source and Read path by platform

**Section:** Detail panel provenance · **Milestone:** independent of parity · **Status:** done
**Depends on:** ENHANCE-09 · **Index:** [work items](README.md)

## What this is

The detail pane prints Source and Read path above the description. Both come from `detailRegistry`, one static map keyed by tab, section, and label. Every entry was written against Linux: `/proc/stat`, `/proc/meminfo`, `MSR`, `hwmon`, `/sys/devices/system/cpu`, `/etc/os-release`. `lookupDetail` never consults the OS, so a Windows install shows a Linux path beside a value that came from a Win32 call or the registry. A reader on Windows learns the wrong mechanism.

The Windows reads already exist in `pkg/*_windows.go`, so this item records them. It adds no source.

## How to do it

1. Add a `platform` type with `platformLinux`, `platformWindows`, and `platformOther`. Make `platformLinux` the zero value, so fixtures and the corpus stay on Linux without further setup.
2. Replace the map values with `detailEntry`, holding a `Linux` and a `Windows` `provenance` (Source plus Read path). Two helpers keep the map readable: `shared` for an entry that is the same on both systems, and `piecewise` for one that differs.
3. Change the lookup to `lookupDetail(reference, platform)`. `platformOther` returns an empty Source and Read path rather than another system’s text.
4. Add `platform` to `Model`. `New` sets `currentPlatform()` from `runtime.GOOS`; `newModel` leaves the zero value, and `masterCaseContent` passes `platformLinux` explicitly so the frozen corpus stays OS-independent.
5. Fill the Windows column for the entries below. Keep `CPUID`, `DMI`, `config`, `bench`, `build`, and `os/user` entries as `shared`, because both systems read them through the same mechanism.
6. Correct two shared entries while here. `Hostname` claims `/proc/sys/kernel/hostname` but the collector calls `os.Hostname`. `Operating System Platform` claims `/etc/os-release` but the value is `runtime.GOOS`.

| Entry | Windows Source | Windows Read path |
| --- | --- | --- |
| CPU, `#0 P-core`, `Cores` | Win32 API | `GetLogicalProcessorInformationEx` |
| CPU, `Count`, `Cores` | Win32 API | `GetLogicalProcessorInformationEx` |
| CPU, `Count`, `Threads` | Win32 API | `GetLogicalProcessorInformationEx` |
| CPU, `Clocks`, `Core Speed` | Win32 API | `CallNtPowerInformation` |
| CPU, `Clocks`, `Bus Speed` | SMBIOS | `GetSystemFirmwareTable` |
| CPU, `Clocks`, `Usage` | Win32 API | `GetSystemTimes` |
| Caches, `L1 Cache`, `Size` | Win32 API | `GetLogicalProcessorInformationEx` |
| Caches, `L2`, `Size` | Win32 API | `GetLogicalProcessorInformationEx` |
| System, `System`, `UEFI Boot` | Win32 API | `GetFirmwareType` |
| System, `Operating System`, `Name` | Registry | `SOFTWARE\Microsoft\Windows NT\CurrentVersion` |
| System, `Operating System`, `Kernel` | Win32 API | `RtlGetVersion` |
| System, `Operating System`, `Uptime` | Win32 API | `GetTickCount64` |
| System, `Memory`, `Used` | Win32 API | `GlobalMemoryStatusEx` |
| System, `Memory`, `Free` | Win32 API | `GlobalMemoryStatusEx` |
| System, `Firmware`, `UEFI Boot` | Win32 API | `GetFirmwareType` |
| System, `Firmware`, `Secure Boot` | Registry | `SYSTEM\CurrentControlSet\Control\SecureBoot\State` |
| Graphics, `Card 0`, `Temperature` | unavailable | `—` |
| Graphics, `Card 1`, `Temperature` | unavailable | `—` |

The registry path in the panel drops the `HKEY_LOCAL_MACHINE` prefix, because `registry.OpenKey` adds it and the prefix eats the value column.

## Verification

- `TestDetailProvenanceByPlatform` covers CPU Usage, Caches L1 Size, System Secure Boot, and Graphics Temperature on both platforms, and pins the unavailable pair.
- `TestDetailWindowsHasNoLinuxPaths` resolves every registry key and every fixture reference under `platformWindows` and fails on `/sys`, `/proc`, `/etc`, `sysfs`, `hwmon`, or `MSR` in either field.
- `TestDetailOtherPlatformIsEmpty` pins the empty result for `platformOther`.
- `TestMasterCorpus` passes after the three System goldens are regenerated. The diff is the corrected `Operating System Platform` entry, which is the first row the System tab selects.
- `go test ./internal/tui -count=1`, `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.

## Risk

The value column holds 25 characters at 100 columns, so `GetLogicalProcessorInformationEx` and the Secure Boot key truncate. The pane already truncates values, and BUG-02 freezes what the Windows panel looks like. If a truncated string stops identifying the source, shorten the string instead of widening the column.

## Result

`Model.platform` is set by `New` from `runtime.GOOS`, and `masterCaseContent` pins the Linux value so the corpus renders the same on every host. Registry values are `detailEntry`, with `shared` and `piecewise` helpers. The two shared corrections (`os.Hostname`, `runtime.GOOS`) apply to both systems. A later request moved the keys from tab, section, and label to tab and label, and filled the remaining fields; the deviation entry records that change. `TestDetailProvenanceByPlatform`, `TestDetailWindowsHasNoLinuxPaths`, and `TestDetailOtherPlatformIsEmpty` pass.

Three Linux goldens changed, all inside the `Operating System` frame, because `Operating System Platform` is the first row the System tab selects. Windows truncation lands where the item predicted: the 100x40 CPU pane reads `GetLogicalProcessorInform`.
