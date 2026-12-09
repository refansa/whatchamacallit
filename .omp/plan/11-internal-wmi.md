# Internal WMI thermal query

**Status:** accepted and implemented by WMI-01.

## Goal

Remove `github.com/yusufpapurcu/wmi` from the module graph and implement the one WMI query the tool uses, `SELECT CurrentTemperature FROM MSAcpi_ThermalZoneTemperature` in `root\wmi`, inside `pkg/hwmon` on top of the existing `go-ole` COM binding.

The field, the model, and the Linux path do not change. Only the Windows temperature source changes owner.

## Current state

`pkg/hwmon/temperature_windows.go` imports the external module and calls:

```go
wmi.QueryNamespace(thermalZoneQuery, &zones, "root/wmi")
```

The external module provides a generic WQL client: `Query`, `QueryNamespace`, `CallMethod`, `CreateQuery`, reflection over destination structs, a reusable `Client`, and a deprecated `SWbemServices` wrapper. The thermal query uses only `QueryNamespace` and a two-field struct.

The query path is a thin layer over `go-ole`: `CoInitializeEx`, `oleutil.CreateObject("WbemScripting.SWbemLocator")`, `ConnectServer`, `ExecQuery`, the `_NewEnum` property, `IEnumVARIANT.Next`, and `VARIANT.Value`.

| Module | Version | Role | Decision |
| --- | --- | --- | --- |
| `github.com/yusufpapurcu/wmi` | v1.2.4 | generic WQL client and reflection decoder | remove |
| `github.com/go-ole/go-ole` | v1.2.6 | COM, IDispatch, VARIANT, BSTR | keep |
| `golang.org/x/sys` | v0.38.0 | Windows syscalls elsewhere | keep |

The WMI module is 864 production lines in two files, `wmi.go` at 603 and `swbemservices.go` at 261, plus tests. The `go-ole` module is several thousand lines across its top-level package and `oleutil`. The WMI package is small because it delegates every COM operation to `go-ole`.

## Decision

Implement `thermalZones() ([]thermalZone, error)` in `pkg/hwmon/wmi_windows.go` and remove `yusufpapurcu/wmi`. Keep `go-ole`.

Reasons:

- The query has exactly one consumer, `pkg/hwmon`. ADR-001 says a package boundary needs a second consumer or an independent invariant. A new `internal/wmi` or `pkg/wmi` would be a one-caller boundary. Extract the session helper when GPU-01 or CPU-02 adds a second WMI query.
- The external module's generic features, reflection decoding, `CreateQuery`, `Client`, and `SWbemServices`, are unused. The thermal query needs one string field.
- `go-ole` is the COM layer, not the WMI layer. Replacing it means raw `IWbemLocator`, `IWbemServices`, `IEnumWbemClassObject`, and `IWbemClassObject` vtables, plus BSTR, VARIANT, and HRESULT handling. That is a separate project with Windows-only verification, and it is not part of this plan.

Reopen the `go-ole` decision if the module is abandoned, a security issue appears, or the module graph size becomes a requirement. The rejected alternative is recorded at the end of this document.

## Target shape

Files:

| File | Build | Contents |
| --- | --- | --- |
| `pkg/hwmon/wmi_windows.go` | `windows` | `thermalZone`, `thermalZoneQuery`, `thermalZones`, the COM session helper |
| `pkg/hwmon/temperature_windows.go` | `windows` | `Temperature`, `kelvinTenthsToCelsius`, `errNoTemperatureSensor`; calls `thermalZones` |
| `pkg/hwmon/wmi_windows_test.go` | `windows` | env-gated thermal-zone integration test |

API:

```go
type thermalZone struct {
	CurrentTemperature uint32
}

func thermalZones() ([]thermalZone, error)
```

There is no exported API and no new package. The type and query are unexported because only this file and its test use them.

## Query sequence

1. Call `runtime.LockOSThread` and defer `runtime.UnlockOSThread`; COM apartments are per-thread.
2. Call `ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED)`. Accept success and `S_FALSE`, which means the thread was already initialized. Defer `ole.CoUninitialize`.
3. Call `oleutil.CreateObject("WbemScripting.SWbemLocator")`, then `QueryInterface(ole.IID_IDispatch)`.
4. Call `oleutil.CallMethod(locator, "ConnectServer", nil, "root\\wmi")` and take the result as an `IDispatch`. The first argument is the server; `nil` means the local machine.
5. Call `oleutil.CallMethod(service, "ExecQuery", thermalZoneQuery)` and take the result as an `IDispatch`.
6. Read the `_NewEnum` property and convert it with `ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)`.
7. Call `Next(1)` until the returned length is zero. For each item, take the `IDispatch` and read `CurrentTemperature`.
8. Decode the `VARIANT` value as `int32` or `uint32`; accept `int64` and `uint64` if the provider reports them.
9. Clear every `VARIANT` and release every `IDispatch`, `IUnknown`, and enumerator in reverse creation order.
10. Return the slice. An empty slice means the provider has no thermal zone.

The query is local only. There is no remote host, no credentials, and no authentication.

## Rules

- Use the first zone, matching the current behavior. Do not filter on `Active`.
- An empty result is not an error; `temperature_windows.go` converts it to `errNoTemperatureSensor`.
- A missing or disabled WMI service, or a provider error, propagates as an error; the field becomes `StateUnknown`, not a crash.
- `CoInitializeEx` returning `S_FALSE` still requires one matching `CoUninitialize`.
- Cleanup runs in reverse order on every return path.
- The query string stays a package constant. No user input reaches it.

## Testing

Linux cannot execute the COM path. The plan uses these checks:

- Linux: `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -count=1` for the unchanged Kelvin conversion, plus `go build ./...`, `go vet ./...`, `gofmt -l .`, `golangci-lint run ./...`, and `task addlicense-check`.
- Windows cross: `GOOS=windows GOARCH=amd64 go build ./...`, `GOOS=windows GOARCH=amd64 go vet ./...`, and `GOMAXPROCS=2 nice -n 19 GOOS=windows GOARCH=amd64 go test -p 1 -c -o /tmp/hwmon.test.exe ./pkg/hwmon`.
- Windows host: `GOMAXPROCS=2 WMI_INTEGRATION=1 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -run TestThermalZones -v` asserts at least one zone and a temperature between 200 K and 400 K.
- Module graph: `go list -m all` contains `go-ole` and no longer contains `yusufpapurcu/wmi`.
- Literal checker: zero violations.

## Work items

| ID | Item | Depends on | Proof |
| --- | --- | --- | --- |
| WMI-01 | Implement the session and thermal query, cut over `pkg/hwmon`, remove the module | - | Windows build; hwmon tests; `go list -m all` |
| WMI-02 | Windows thermal-zone integration test | WMI-01 | Windows integration run; cross-compiled test |
| WMI-03 | Decision record and final audit | WMI-02 | lint, license, literal check, module audit |

The chain is linear and acyclic. The items are infrastructure work and are not counted in the parity total in [09-work-breakdown.md](09-work-breakdown.md).

## Verification ladder

```sh
gofmt -l .
go build ./...
go vet ./...
GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -count=1
GOOS=windows GOARCH=amd64 go build ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOMAXPROCS=2 nice -n 19 GOOS=windows GOARCH=amd64 go test -p 1 -c -o /tmp/hwmon.test.exe ./pkg/hwmon
go list -m all | grep -E 'yusufpapurcu|go-ole'
golangci-lint run ./...
task addlicense-check
```

The Windows host check is the only one that exercises the query:

```sh
GOMAXPROCS=2 WMI_INTEGRATION=1 nice -n 19 go test -p 1 -parallel 1 ./pkg/hwmon -run TestThermalZones -v
```

## Out of scope

- Replacing `go-ole` with raw COM.
- A generic WQL client, remote WMI, event subscriptions, or classes other than `MSAcpi_ThermalZoneTemperature`.
- Multiple-zone selection policy, `Active` filtering, or per-core temperature.
- A `pkg/wmi` package until a second WMI query exists.

## Rejected alternative: raw COM without go-ole

The alternative removes both modules and calls COM directly. It needs `CoCreateInstance`, the `IWbemLocator`, `IWbemServices`, `IEnumWbemClassObject`, and `IWbemClassObject` vtables, `BSTR` allocation, `VARIANT` layout and clearing, `HRESULT` mapping, and the vtable indices from `wbemcli.h` and `wbemidl.h`. The estimate is 400 to 600 lines, all Windows-only, with no runtime test on the development host.

That work is larger than the WMI wrapper it replaces and carries a higher risk of a wrong vtable index or a layout mistake that only appears on Windows. It becomes reasonable only if `go-ole` itself must be removed. If that requirement appears, write a separate plan and keep the `thermalZones` API stable so the swap is local to `wmi_windows.go`.
