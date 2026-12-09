# CPU-11: Temperature label

**Section:** CPU tab · **Milestone:** M3 · **Status:** done
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X shows one temperature for the selected core, chosen by matching hwmon labels: `Core N` for `coretemp` and `k8temp`, `Tdie` for `k10temp` and `zenpower`, and a bare `temp1_input` for `k10temp` as a second try. Getting the label rules right matters more than the read itself, because the wrong sensor is off by tens of degrees.

## How to do it

1. Create `pkg/hwmon/discover.go` that walks `/sys/class/hwmon/hwmon*/`, reads `name`, and returns a driver-tagged device with its sensor files.
2. Implement the five rules exactly, in order: `coretemp` with `temp*_label` matching `Core N`, `k8temp` with the same, `k10temp` with `Tdie`, `k10temp` with `temp1_input`, `zenpower` with `temp1_input`. On a match, replace `_label` with `_input`.
3. Add the generic fallback: any `temp*_label` containing `CPU`, case-insensitive.
4. Read the chosen input, divide by 1000, and format through `format.Temperature` so the configured unit applies.
5. On Windows, read the ACPI thermal zone through WMI and return the single zone value; keep per-core temperature unavailable and say so in the detail. Use `github.com/yusufpapurcu/wmi`, the maintained fork of the original StackExchange package.

## Verification

- One hwmon fixture directory per driver, including a `k10temp` that has both `Tdie` and `temp1_input` so the ordering is proven.
- A fixture with two `coretemp` chips asserting the selected core index picks the right label, which is where a naive `temp1_input` read fails.
- Temperature unit test: the same fixture renders `°C`, `°F`, `K`, and `Ra` at the same source value.
- Live check: the value is within 2 degrees of `sensors` output on the same host.
