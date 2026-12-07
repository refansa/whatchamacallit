# SYS-02: Kernel

**Section:** System tab · **Milestone:** M1 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Today the field holds `runtime.GOOS`, which prints `linux`. CPU-X prints `Linux 6.8.0`. This item replaces the placeholder with a real release string and formats it the way CPU-X does.

## How to do it

1. On Linux, call `uname` through `golang.org/x/sys/unix.Uname` and format `%s %s` from `Sysname` and `Release`, trimming the NUL padding.
2. On Windows, call `RtlGetVersion` through `ntdll` as the existing `windows_version.go` already does, and format `Windows <major>.<minor>.<build>` with the build number, which is what a reader needs to identify the release.
3. Reuse or replace the existing `OSVERSIONINFOEXW` code; keep the hand-rolled struct only where `x/sys/windows` has no alias, and pin it with a size assertion test.
4. Format through the shared helper so the row is one string, not two fields.

## Verification

- A `uname` fixture asserts `Linux 6.8.0-45-generic` reformats to the CPU-X shape.
- A Windows version fixture asserts the build number appears, and that the struct size matches what the API expects.
- Live comparison against `uname -sr` and against `cpu-x --dump`.
