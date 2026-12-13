# WIN-08: Honest CPU temperature and usage rows

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** CPU-11, CPU-16 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

`Temp.` is blank when the machine exposes no ACPI thermal zone, and `Usage` prints `0.00 %` in every one-shot command because `cpuusage.Sampler` returns zero on its first sample. Both look like real readings. The TUI is correct because it samples again on the next tick.

## How to do it

1. Add a typed error for an empty thermal zone list in `pkg/hwmon`, return it from `Temperature` on Windows, and map it in `internal/collect/cpu.go` to `Unavailable("no ACPI thermal zone on this platform")`.
2. Give `internal/collect.CPU` a warm-up option: sample usage once, wait 100 ms, sample again, and render the second value. Set it in `cmd/cpu` and `cmd/report`; leave the TUI on its tick.
3. When the sampler cannot produce a delta, render `Unknown("needs two samples")` instead of `0.00 %`.
4. Keep the existing `cpuusage` API; the wait belongs to the collector or the command, not the sampler.

Implemented: `hwmon.ErrNoThermalZone` covers an absent ACPI class and an empty zone list, and the CPU collector renders it as `Unavailable` with `no ACPI thermal zone on this platform`. `CPU.Warmup` samples once, waits 100 ms, and samples again; `cmd/cpu` and `cmd/report` enable it, while the TUI keeps its tick. A first sample without a delta renders `Unknown("needs two samples")`. Live output: `Temp. —`, `Usage 28.33 %`.

## Verification

- On the captured host, `go run . cpu` shows `Temp.` as `—` with the no-zone detail.
- `go run . cpu` prints a nonzero usage or an explicit unknown, never a false `0.00 %`.
- The TUI updates usage on the second tick as it does today.
- `go test ./internal/collect ./pkg/cpuusage` passes.
