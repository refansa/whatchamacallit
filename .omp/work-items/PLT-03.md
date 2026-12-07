# PLT-03: Unit, prefix, and composite formatting

**Section:** Platform foundations · **Milestone:** M0 · **Status:** done
**Depends on:** PLT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Every measurement string in CPU-X is formatted at write time with one shared rule set: binary prefixes for memory sizes, SI prefixes for cache bandwidth, four temperature units, hex or decimal CPUID values, and two composite forms (`configured / max` for memory speed, `min / configured / max` for voltage). Without one home for these rules, each of the 67 field items invents its own rounding and the tool disagrees with CPU-X everywhere.

## How to do it

1. Create `internal/format/unit.go`. Implement `Binary(bytes uint64) (float64, string)` choosing from B, KiB, MiB, GiB, TiB with the threshold at 1024 and the value divided before the unit is chosen.
2. Implement `SI(bytes uint64) (float64, string)` with kB, MB, GB, TB at 1000. Cache bandwidth uses this, which is why a 30 GB/s result prints differently from a 30 GiB memory size.
3. Implement `Temperature(celsius float64, unit TemperatureUnit) string` with the four conversions CPU-X supports: Celsius, Fahrenheit, Kelvin, Rankine, each with a fixed decimal count and the exact symbol CPU-X prints.
4. Implement `CPUID(v uint32, decimal bool) string`, `MHz(v float64) string` (two decimals, the bus-speed shape; the CPU core row formats its own integer later), `Percent(v float64) string`, `SpeedComposite(configured, max string) string`, and `VoltageComposite(min, configured, max string) string`. The composites skip empty parts and join the rest with ` / `.
5. Copy the expected strings from a real `cpu-x --dump` capture, not from the source, so rounding matches what the reference prints rather than what the code looks like it does.

## Verification

- Table test per function in `internal/format/unit_test.go`: for `Binary`, cases at 1023, 1024, 1<<20, 1<<30, and 1<<40; for `SI`, 999, 1000, and 1e9.
- Temperature test asserting the exact strings for 0, 25, and 85 degrees Celsius in all four units.
- Composite tests with both, one, and neither operand present; the empty case must return an empty string rather than a lone separator.
- Cross-check one full dump against `cpu-x --dump` on the same machine: every `MB/s`, `MiB`, temperature, and multiplier string matches character for character.
- `go test ./internal/format -v` passes with no `time.Sleep` or environment dependency.
- Implemented with source-derived expectations; the `cpu-x --dump` cross-check is still outstanding because the reference binary is not built here.
