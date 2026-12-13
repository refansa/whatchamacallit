# Windows runtime deviations

## The WIN plan keeps the deliberate Windows gaps out of scope

**Item**: the first Windows audit, [16-windows-runtime.md](../plan/16-windows-runtime.md).

**Asked**: create work items for the findings from the first native Windows run.

**Shipped**: nine items, WIN-01 through WIN-09. Windows GPU telemetry, VRAM, VBIOS, API versions, Resizable BAR, the EFI PK row, the codename table, and the CI workflows are excluded.

**Why**: each excluded gap already has a record. GPU-07, GPU-09, GPU-11, GPU-12, and GPU-13 cover the Windows graphics rows in [graphics.md](graphics.md); MB-08 covers the EFI PK row in [motherboard.md](motherboard.md); EXTEND-01 owns codename growth in the parity breakdown; and CI-01 through CI-05 own the workflows. A duplicate item would either reopen a decision the deviations close or double-count the parity work.

**Risk**: a reader who sees an empty Windows row will not find an item for it. The area deviations remain the record, and WIN-07 covers only the GPU name and bus defects, not the missing sensors or VRAM.

## WIN-04: the renormalize stayed out of the index

**Item**: WIN-04, CRLF line endings.

**Asked**: add `.gitattributes` and renormalize, using `git add --renormalize .`.

**Shipped**: `.gitattributes` plus an in-place conversion of the worktree files that `git ls-files --eol` reported as `w/crlf`. Nothing was staged.

**Why**: the index already held LF blobs, so staging the conversion would have captured unrelated work and produced no content change. The worktree was the only side carrying CRLF.

**Risk**: `git status` keeps showing the converted files as modified until the next `git add`, because their cached size still reflects CRLF. `git diff` is empty for them, so the review shows no content change.

## WIN-05: the graphics helpers stayed in the shared file

**Item**: WIN-05, platform-gated collector tests.

**Asked**: split `graphics_test.go` helpers into a shared file, then gate the Linux-only tests.

**Shipped**: only the three Linux-semantics graphics tests moved to `graphics_linux_test.go`. `graphics_test.go` keeps the helpers and the platform-neutral tests with no build tag.

**Why**: the shared file is not gated, so the Windows test file still compiles against the helpers. Moving them into a separate file would have changed the layout without changing behavior.

**Risk**: a future change to a helper affects both platforms. That is the intent, since the helpers only inject fakes and describe Linux-shaped adapter data.

## WIN-07: LocationInformation and DeviceDesc are indirect strings

**Item**: WIN-07, PCI bus address and names on Windows.

**Asked**: parse `PCI bus %d, device %d, function %d` from `LocationInformation`, and read `FriendlyName` or `DeviceDesc` for the model.

**Shipped**: `parseLocation` accepts both the literal form and the indirect form `@System32\drivers\pci.sys,#65536;PCI bus %1, device %2, function %3;(3,0,0)`, taking the trailing tuple. The model comes from `FriendlyName` when present, otherwise `DeviceDesc` with the text after the last `;` when the value starts with `@`. Enumeration keeps only devices that SetupAPI reports present, so phantom registry entries from removed cards no longer outrank the working adapter.

**Why**: the captured host stores both values as indirect strings; `FriendlyName` is absent for the display adapter and the chipset. A literal-only parser would return no BDF on this firmware.

**Risk**: a `DeviceDesc` whose indirect string has a `;` after the display text is truncated at the last one. The vendor fallback map covers six IDs; an unlisted vendor still renders its hex ID. If SetupAPI fails, the presence set is nil and the registry enumeration runs unfiltered, so phantom entries can reappear.

## WIN-07: phantom PCI entries chose the primary adapter

**Item**: WIN-07, PCI bus address and names on Windows.

**Asked**: the Graphics Model row showed an NVIDIA GeForce GT 740 on a host whose only present display adapter is an NVIDIA GeForce RTX 3050.

**Shipped**: `pci.Read` filters the registry enumeration through a present set built with `SetupDiGetClassDevsEx(..., DIGCF_PRESENT|DIGCF_ALLCLASSES, ...)`. Stale GT 740, AMD HD 7670, and Basic Display Adapter entries are dropped; the RTX 3050 is the only adapter and becomes primary.

**Why**: `Enum\PCI` keeps entries for removed hardware, and `finalize` sorts by bus id and marks the first adapter primary. The phantom GT 740 sat at `0000:01:00.0`, ahead of the working card at `0000:03:00.0`.

**Risk**: the filter runs only on a live host and has no fixture test; if SetupAPI fails, enumeration falls back to the unfiltered registry walk. Primary is still the lowest bus id, not the adapter with a connected display.

## WIN-08: a missing thermal class is an absent temperature source

**Item**: WIN-08, honest CPU temperature.

**Asked**: return a typed error for an empty thermal zone list and map it to `Unavailable`.

**Shipped**: `thermalZones` treats `WBEM_E_NOT_SUPPORTED` and `WBEM_E_INVALID_CLASS` from `ExecQuery` or `IEnumVARIANT.Next` as an absent class and returns an empty list. `Temperature` maps that to `ErrNoThermalZone`, and the collector renders `Unavailable`.

**Why**: on the captured host `MSAcpi_ThermalZoneTemperature` is not supported; `ExecQuery` succeeds but `Next` returns `0x8004100C`, so the empty-list path alone never ran.

**Risk**: a broker that reports `WBEM_E_NOT_SUPPORTED` for a transient reason is read as a platform gap. Any other WMI error still surfaces as `Unknown` with its text.

## WIN-09: memory failures render as unavailable

**Item**: WIN-09, one degradation policy.

**Asked**: `Unavailable` for a platform or source that does not exist, `Unknown` for a read that failed, and memory fills its tab with unavailable rows before returning the error.

**Shipped**: memory fills `Unavailable` rows, while other read failures such as a CPU temperature error use `Unknown` and render `?`.

**Why**: the memory table is a whole-source failure; the verification in the item asks for `—` rows there. A per-row read failure stays `Unknown`.

**Risk**: a reader may expect a failed DMI read to render `?`. The memory tab is the exception, and the returned error still names the cause.

## WIN-06: helpers were tagged in place, and lint findings came in waves

**Item**: WIN-06, Windows lint lane.

**Asked**: move `coreTypeGroup`, `buildTypes`, and `purposeRank` into a `_linux.go` file, or tag the file by use, then fix the nine `errcheck` and two `errorlint` findings.

**Shipped**: `pkg/topology/types.go` carries `//go:build linux`; the other helpers moved to `monitor_linux.go` and `parse_linux.go`. The first lint pass also exposed three `errcheck` findings in `pkg/cpufreq/freq_windows.go`, `pkg/pci/enum_windows.go`, and `pkg/sysinfo/windows_osname.go`, fixed in the same pass.

**Why**: `types.go` contains only the three Linux helpers, so a build tag is smaller than a new file. The extra findings were hidden behind the first batch because the linter reports each file once it compiles cleanly.

**Risk**: a helper added to `pkg/topology/types.go` later would become Linux-only silently. The file name no longer suggests that.

## WIN-09: the HTML golden changed with the tree

**Item**: WIN-09, one degradation policy.

**Asked**: render `Unknown` as `?` in the tree and the table, update the render and TUI goldens, and add `detail` to JSON.

**Shipped**: the HTML renderer also changed, because it calls `render.ValueText`, and its golden was regenerated.

**Why**: the three renderers share one value-text function, so the state policy applies to HTML without a separate edit.

**Risk**: none identified. The HTML report now carries the same `?` and `—` markers as the terminal output.

## WIN-02: WMI enumeration ends with S_FALSE

**Item**: WIN-02, WMI fallback for board, BIOS, and DIMMs.

**Asked**: read `Win32_BaseBoard`, `Win32_BIOS`, and `Win32_PhysicalMemory` and merge them when SMBIOS has no data.

**Shipped**: the three queries, the collector fallback, and an `S_FALSE` guard in the enumeration loop of both `pkg/dmi/wmi_windows.go` and `pkg/hwmon/wmi_windows.go`.

**Why**: `IEnumVARIANT.Next` returns `S_FALSE` after the last row, and go-ole surfaces that success code as `Incorrect function.`. The old loop returned it as a failure, so every query with at least one row failed after the first row; the thermal loop had the same latent bug.

**Risk**: none identified. The guard breaks only on `S_FALSE`, and a real HRESULT error still fails the query.
