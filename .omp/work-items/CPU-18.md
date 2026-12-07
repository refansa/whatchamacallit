# CPU-18: Multiplier label

**Section:** CPU tab · **Milestone:** M3 · **Status:** open
**Depends on:** CPU-17, CPU-19 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The multiplier row shows the current ratio and, when known, the range: `x 39.75 (22.00-40.00)`. It is computed, not read, from core speed divided by bus speed, which means both inputs must be correct before this row can be trusted.

## How to do it

1. Add `format.Multiplier(current, min, max float64) string` implementing CPU-X’s three cases: no bounds gives `x %.2f`, both bounds gives `x%4.1f (%.*f-%.*f)`, one bound gives the same with `?` in place of the missing value.
2. Compute `current` as `coreSpeedMHz / busSpeedMHz`. Guard against a zero bus speed by leaving the row empty with a detail, not by dividing.
3. Read min and max multipliers from MSR when available, else from `/sys/devices/system/cpu/cpuN/cpufreq/cpuinfo_{min,max}_freq` divided by the bus clock, matching CPU-X’s fallback.
4. Preserve CPU-X’s decimal-width rule: fewer than 10 gives one decimal, 10 or more gives none, per bound independently.

## Verification

- Formatter table test for all three cases, including one bound at 9.5 and one at 12.
- Zero-bus test asserts an empty row and no panic.
- Integration test: build a dump from fixtures and compare the multiplier string to a captured `cpu-x --dump` from a machine with the same values.
- Range test where min exceeds max (bad firmware) asserts the row still renders rather than swapping inputs silently.
