# SYS-00: Hostname (already shipped)

**Section:** System tab · **Milestone:** none · **Status:** done
**Depends on:** none · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The one row of the gap table that needs no work. `os.Hostname` already returns the value the System tab shows, on both OSes, and CPU-X reads the same source through `uname`. This item exists so the count reconciles and so a later change to the System tab does not silently drop the field.

## Dependency

Issue #10 asks for the CLI and tab shape to be re-determined. Whether the User block stays a ninth tab or becomes a section inside System decides what `system info` prints, so this item and the shape of the tab list are settled together with that issue.

## How to do it

1. Do not move the read out of `pkg/sysinfo`; it is one line and it works.
2. Add a regression test asserting the value equals `os.Hostname()` for the running machine, so a refactor of the System tab cannot lose it.
3. Keep the CPU-X behaviour where `--issue-fmt` replaces the hostname with `sensitive data`; that belongs to the issue-diagnostics item, not here.

## Verification

- `go test ./pkg/sysinfo -run TestHostname` passes and compares against `os.Hostname()`.
- The value appears in every renderer: the CLI table, the dump, the JSON, and the HTML report.

## Implementation notes

`pkg/sysinfo.Hostname` wraps `os.Hostname`, and the System collector defaults to it, so the read lives where the item says it does. `TestHostname` compares against `os.Hostname` for the running machine, and `TestHostnameReachesEveryRenderer` fills the System tab with a stubbed hostname and asserts the value survives the tree, the table, the JSON, and the HTML.

The issue report already replaces the hostname with `sensitive data`, and that stays with PLT-10.
