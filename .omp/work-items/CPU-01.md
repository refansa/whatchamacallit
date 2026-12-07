# CPU-01: Vendor label

**Section:** CPU tab · **Milestone:** M2 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The CPU tab opens with the vendor, and CPU-X prints a curated name rather than the raw CPUID string: `GenuineIntel` becomes `Intel`, `AuthenticAMD` becomes `AMD`, and 27 other vendors get their marketing names. This item builds that mapping on both OSes and gives every later CPU item an architecture switch to read from.

## How to do it

1. Add `pkg/cpuid/vendor.go` with a `Vendor` enum and a `map[string]Vendor` keyed by the 12-byte CPUID leaf 0 string. Copy the 29 names from CPU-X’s table in `src/core/libcpuid.cpp`, including the obscure ones (`Cyrix`, `NexGen`, `Transmeta`, `UMC`) because they cost nothing and prevent a blank row on old hardware.
2. Read leaf 0 through `x/sys/cpu` where it exposes the string, else hand-write the CPUID instruction behind a small per-architecture file. On ARM64 there is no leaf 0, so return `Unknown` and let the ARM item fill the identity instead.
3. Add `vendor_windows.go` reading `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0\VendorIdentifier` through `golang.org/x/sys/windows/registry` as a cross-check, not as the primary source. Prefer CPUID, because the registry value can be spoofed by a VM.
4. Add `vendor_linux.go` falling back to `/proc/cpuinfo` `vendor_id` only when the CPUID read fails, which happens under some sandboxes.
5. Map unknown strings to the CPU-X literal `unknown` rather than an empty string, matching `cpuvendors.at(VENDOR_UNKNOWN)`.

## Verification

- `go test ./pkg/cpuid -run TestVendorMapping` covers `GenuineIntel`, `AuthenticAMD`, `CentaurHauls`, `ARM`, and a synthetic unknown string.
- Fixture test over a saved CPUID leaf 0 dump per vendor; the table is committed as `testdata/cpuid/leaf0_<vendor>.bin`.
- A machine without CPUID access (simulate with a stub reader) returns `Unknown` and renders `unknown`, never an empty row.
- Cross-check against `cpu-x --dump` on the same host: the Vendor line matches exactly.
