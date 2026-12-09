# WMI-01: Internal thermal query and cutover

**Section:** Windows WMI · **Milestone:** infrastructure · **Status:** done
**Depends on:** - · **Index:** [11-internal-wmi.md](../plan/11-internal-wmi.md)

## What this is

`pkg/hwmon/temperature_windows.go` reads the ACPI thermal zone through `github.com/yusufpapurcu/wmi`. That module is a generic WQL client with reflection decoding, a reusable client, and a deprecated `SWbemServices` wrapper. The tool uses one query and one field. This item implements that query in `pkg/hwmon/wmi_windows.go` on top of `go-ole`, switches the temperature source to it, and removes the external WMI module from the build.

The item is one change, not a multi-step migration, because an unexported `thermalZones` that nothing calls fails the unused check. The implementation and the cutover land together.

## How to do it

1. Add `pkg/hwmon/wmi_windows.go` with `//go:build windows` and a reference block naming the Microsoft WMI application example, `SWbemLocator`, `SWbemLocator.ConnectServer`, `SWbemServices.ExecQuery`, and `MSAcpi_ThermalZoneTemperature`.
2. Define `thermalZoneQuery` as `SELECT CurrentTemperature FROM MSAcpi_ThermalZoneTemperature` and `thermalZone` with one `CurrentTemperature uint32` field.
3. Implement `thermalZones() ([]thermalZone, error)` in this order:
   - `runtime.LockOSThread` with a deferred `runtime.UnlockOSThread`.
   - `ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED)`. Accept success and `S_FALSE`; defer `ole.CoUninitialize` for both.
   - `oleutil.CreateObject("WbemScripting.SWbemLocator")`, then `QueryInterface(ole.IID_IDispatch)`.
   - `oleutil.CallMethod(locator, "ConnectServer", nil, "root\\wmi")` and take the result as an `IDispatch`. `nil` is the local server.
   - `oleutil.CallMethod(service, "ExecQuery", thermalZoneQuery)` and take the result as an `IDispatch`.
   - Read `_NewEnum`, convert it with `ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)`.
   - Call `Next(1)` until the length is zero. For each item, take the `IDispatch` and read `CurrentTemperature`.
   - Decode the `VARIANT` as `int32` or `uint32`; accept `int64` and `uint64` if the provider reports them. Anything else is an error.
   - Clear every `VARIANT` and release every `IDispatch`, `IUnknown`, and enumerator in reverse creation order.
4. Return an empty slice when the provider returns no zones. Do not treat that as an error.
5. In `pkg/hwmon/temperature_windows.go`, remove the `github.com/yusufpapurcu/wmi` import, the local `thermalZone` type, and the local `thermalZoneQuery` constant. Call `thermalZones()` and keep the existing empty-slice handling, `kelvinTenthsToCelsius`, and `errNoTemperatureSensor`.
6. Run `go mod tidy`. Confirm `github.com/yusufpapurcu/wmi` leaves `go.mod` and `go.sum`, and `github.com/go-ole/go-ole` moves to the direct block because `pkg/hwmon` now imports it.
7. Do not change the model, the `Temp.` label, the Linux path, or the Kelvin conversion.

## Verification

- `gofmt -l .` is clean.
- `go build ./...`, `go vet ./...`, and `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -count=1` pass on Linux.
- `GOOS=windows GOARCH=amd64 go build ./...` and `GOOS=windows GOARCH=amd64 go vet ./...` pass.
- `GOMAXPROCS=2 nice -n 19 GOOS=windows GOARCH=amd64 go test -p 1 -c -o /tmp/hwmon.test.exe ./pkg/hwmon` produces a test binary.
- `go list -m all | grep -E 'yusufpapurcu|go-ole'` shows `go-ole` only.
- `grep -rn 'yusufpapurcu' --include='*.go' --include='go.mod' --include='go.sum' .` returns nothing.
- `golangci-lint run ./...`, `task addlicense-check`, and the composite-literal checker pass.
- `git diff go.mod go.sum` contains only the WMI removal and the `go-ole` promotion.
