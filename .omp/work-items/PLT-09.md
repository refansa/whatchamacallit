# PLT-09: Configuration file and environment overrides

**Section:** Platform foundations · **Milestone:** M9 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X exposes settings for the temperature unit, refresh interval, default tab, each selection index, CPUID decimal mode, and daemon autostart, plus environment variables that force a fallback or pin the bus clock. This item gives the tool the same controls: a file, a documented set of environment variables, and per-subsystem disable switches so a firmware bug in one source cannot take down the tool.

## How to do it

1. Create `internal/config/config.go` with a struct covering the settings above. Load from `os.UserConfigDir()/whatchamacallit/config.json`, falling back to built-in defaults when the file is absent.
2. Use `encoding/json` rather than adding a TOML dependency. The file is small, and stdlib keeps the build free of new modules. Unknown keys are an error, so a typo is visible instead of silently ignored.
3. Add environment variables: `WHA_BCLK` overrides the bus clock, `WHA_DISABLE` takes a comma list of subsystems (`pci`, `dmi`, `hwmon`, `msr`, `smbus`) and forces their fields to `StateUnavailable`, and `WHA_FORCE_FALLBACK` takes the same `temp,volt,freq,mult` names CPU-X uses.
4. Precedence is flag over environment over file over default. Implement it in one `Resolve` function and test the matrix, not in each command.
5. Gate each collector on its switch at registry build time in `internal/model/collector.go`, so a disabled subsystem costs no read and produces an unavailable state rather than a failure.

6. Add `collect.All()` as the collector registry: the ordered set of every collector the whole-model renderers use. `report` and `tui` consume it, while `system info` keeps the System and User collectors and each per-tab command keeps its own narrow list. Apply the `WHA_DISABLE` switch when the registry is built, and register each collector's tab in the TUI refresh mapping so the ticker reruns only the visible tab's sources.

## Verification

- `go test ./internal/config -run TestPrecedence` covers all four levels for at least two settings.
- `WHA_DISABLE=dmi go run . report --dump` shows motherboard and memory fields as unavailable and the CPU fields unaffected.
- `WHA_BCLK=100.0` changes the bus speed row and, through it, the multiplier row.
- A malformed config file exits non-zero with the path and the parse error, rather than silently using defaults.
- `report --dump` and the TUI show the CPU tab's Vendor frame once `CPU-01` is present, which proves the registry reaches the whole-model renderers.
- The TUI refresh ticker runs the CPU collector only while the CPU tab is visible, proving the tab mapping covers the new collector.
