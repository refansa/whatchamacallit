# WIN-06: Clean the Windows lint lane

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** WIN-04, WIN-05 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

`task lint` exits 1 on a clean Windows checkout with 23 findings. Nine are `unused`: helpers that only the Linux readers call (`pkg/topology/types.go`, `pkg/gpu/monitor.go`, `pkg/pci/pci.go`, `pkg/hwmon/discover.go`) look dead under Windows build tags. Nine are `errcheck` in Windows files, two are `errorlint` in Windows readers, and three are `gofmt`, which WIN-04 fixes.

## How to do it

1. Move `coreTypeGroup`, `buildTypes`, and `purposeRank` from `pkg/topology/types.go` into a `_linux.go` file, or tag the file by use.
2. Do the same for `Monitorer.query` and `Monitorer.debugRoot` in `pkg/gpu/monitor.go`, `parseHex16`, `parseHex32`, and `parseHex` in `pkg/pci/pci.go`, and `errNoVoltageSensor` in `pkg/hwmon/discover.go`.
3. Fix the `errcheck` findings in `pkg/gpu/enrich_windows.go`, `pkg/pci/enum_windows.go`, `pkg/cpufreq/freq_windows.go`, `pkg/cpuid/brand_windows.go`, `pkg/cpuid/vendor_windows.go`, `pkg/sysinfo/windows_registry.go`, and `pkg/sysinfo/windows_version.go` by checking the error or discarding it with `_ =`.
4. Replace the direct errno comparisons in `pkg/cache/read_windows.go` and `pkg/topology/read_windows.go` with `errors.Is`.
5. Run `gofmt -w` only after WIN-04 so the tree stays LF.

Implemented: `pkg/topology/types.go` is Linux-only, `Monitorer.query` and `debugRoot` moved to `monitor_linux.go`, the PCI hex parsers to `parse_linux.go`, and `errNoVoltageSensor` and `errNoTemperatureSensor` to their Linux readers. Close sites discard their error with `_ =`, the version probe discards its return values, and both errno comparisons use `errors.Is`. `task lint` reports 0 issues and `GOOS=linux go build ./...` passes.

## Verification

- `task lint` exits 0 on Windows.
- `GOOS=linux go build ./...` still passes.
- `go test ./pkg/topology ./pkg/pci ./pkg/gpu ./pkg/hwmon ./internal/lint` passes on both platforms.
- The custom unused-constant test still passes.
