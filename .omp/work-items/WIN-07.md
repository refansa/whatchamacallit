# WIN-07: Resolve the PCI bus address and names on Windows

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** GPU-01, GPU-02 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

The Windows graphics card prints `Bus 4&16866de7&0&0010`, which is the `Enum\PCI` registry instance, not a PCI address. Vendor and model print `0x1002` and `0x1002:0x675B` because `pkg/pci/names.go` only searches Linux paths, so the chipset falls back to `8086:1c5c` as well. The instance name is still needed for the driver lookup, so the fix separates the two identities.

## How to do it

1. In `pkg/pci/enum_windows.go`, read `LocationInformation` from the instance key and parse `PCI bus %d, device %d, function %d` into a new `Device.BusAddress` such as `0000:01:00.0`. Keep `Device.Address` as the registry instance.
2. In `pkg/gpu/gpu.go`, use `BusAddress` for `BusID` and `Address` for `AdapterPaths.InstanceID`.
3. Add a Windows name source: read `FriendlyName` or `DeviceDesc` from the instance key for the model, and map the vendor from the IDs. Use the same source for the chipset row.
4. Keep `pci.ids` as the first source on Linux and do not embed a copy of the file.
5. When `LocationInformation` is absent, return `Unknown("no PCI location")` rather than the instance string.

Implemented: `Device` carries `BusAddress`, `Name`, and a vendor-name fallback. Windows reads `LocationInformation` and `DeviceDesc`; both are indirect strings on the captured host, so the BDF comes from the trailing tuple and the model from the text after the last `;`. Linux sets `BusAddress` from the sysfs BDF. `displayAdapters` uses `BusAddress` for `BusID`, keeps `Address` for the driver lookup, and passes the name and vendor through. The graphics and chipset rows use the name when `pci.ids` is absent. Live output: NVIDIA GeForce GT 740 at `0000:01:00.0`, AMD Radeon HD 7670 at `0000:03:00.0`, and Intel / LPC Controller for the chipset.

## Verification

- A unit test parses `PCI bus 1, device 0, function 0` to `0000:01:00.0`.
- `go run . graphics` prints a BDF and a model name on the captured host.
- `go run . motherboard` resolves the chipset vendor and model.
- A device without `LocationInformation` prints Unknown for Bus, not the registry instance.
