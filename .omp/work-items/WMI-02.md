# WMI-02: Windows thermal-zone integration test

**Section:** Windows WMI · **Milestone:** infrastructure · **Status:** partial
**Depends on:** WMI-01 · **Index:** [11-internal-wmi.md](../plan/11-internal-wmi.md)

## What this is

The internal query has no runtime test on Linux, because the COM path is Windows-only. This item adds a Windows-only integration test that runs the real `MSAcpi_ThermalZoneTemperature` provider and fails when the query, the enumeration, or the `CurrentTemperature` decode stops working. The test is env-gated so it does not run in the ordinary Windows suite on machines without the provider.

## How to do it

1. Add `pkg/hwmon/wmi_windows_test.go` with `//go:build windows` and package `hwmon`, so the test can call the unexported `thermalZones`.
2. Add `TestThermalZones`:
   - Skip with `t.Skip` unless `WMI_INTEGRATION` is set.
   - Call `thermalZones()` and fail on error.
   - Fail when `len(zones) == 0`.
   - Assert every `CurrentTemperature` is between 2000 and 4000, which is 200 K to 400 K in tenths Kelvin. A zero, or a value reported in Celsius rather than tenths Kelvin, fails the bounds.
3. Add a second call in the same test and assert the zone count is stable, which proves the COM session can be created twice in one process after the first cleanup.
4. Keep the test out of the Linux suite through the build tag. The default Windows suite skips it without the environment variable.
5. Do not add a synthetic COM fixture. A fake `IDispatch` would test the fake, not the provider. The cross-compiled test binary is the compile check; the Windows host run is the runtime check.

## Verification

- `GOMAXPROCS=2 nice -n 19 GOOS=windows GOARCH=amd64 go test -p 1 -c -o /tmp/hwmon.test.exe ./pkg/hwmon` produces a test binary.
- On a Windows host with a thermal zone: `GOMAXPROCS=2 WMI_INTEGRATION=1 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -run TestThermalZones -v` passes.
- The same test without `WMI_INTEGRATION` reports a skip, not a failure.
- `go run . cpu` on the same host prints a plausible `Temp.` and no error on stderr.
- `gofmt -l .` and `golangci-lint run ./...` stay clean on Linux.

## Status note

The test is implemented in `pkg/hwmon/wmi_windows_test.go` and cross-compiles for `windows/amd64`. The runtime run needs a Windows host with the thermal zone provider, so the item stays `partial` until `GOMAXPROCS=2 WMI_INTEGRATION=1 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -run TestThermalZones -v` passes there.
