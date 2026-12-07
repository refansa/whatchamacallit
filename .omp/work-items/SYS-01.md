# SYS-01: OS Name

**Section:** System tab · **Milestone:** M1 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The System tab’s first row. Linux already produces the right string from `/etc/os-release`, and this item adds the Windows product name so the row is not empty there. It is small but it is the first collector to exercise the new model end to end.

## How to do it

1. Keep the existing `parseOSRelease` behaviour on Linux: `PRETTY_NAME`, quotes trimmed, `Linux` when absent. Move it behind the collector interface from PLT-02 so it fills a model label rather than a struct field.
2. On Windows, read `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProductName` through `golang.org/x/sys/windows/registry`. On Windows 11 the key still reports `Windows 10`, so combine it with `DisplayVersion` and the build number from the kernel item to produce `Windows 11 Pro`.
3. Add `DisplayVersion` as a secondary read so the string carries the release, which is what CPU-X’s Windows report shows as `Microsoft Windows 11 Professional (x64), Version 24H2`.
4. Keep the label text identical across OSes: `Name`.

## Verification

- A fixture per distro: Ubuntu, Fedora, Arch, Alpine, and a missing file that yields `Linux`.
- A captured Windows registry export fixture asserts the Windows 11 correction, not the misleading `Windows 10`.
- The dump’s `Name` row matches `cpu-x --dump` on Linux.
