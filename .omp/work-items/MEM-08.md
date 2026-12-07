# MEM-08: Voltage composite

**Section:** Memory tab · **Milestone:** M5 · **Status:** open
**Depends on:** MEM-07 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Voltage has three possible values, minimum, configured, and maximum, and CPU-X joins the present ones with their tags. This is the widest composite in the tab and the one most likely to mismatch if empty halves are not skipped.

## How to do it

1. Read `Minimum Voltage`, `Configured Voltage`, and `Maximum Voltage` in millivolts and convert to volts.
2. Add `format.VoltageComposite(min, configured, maximum string) string`, producing `1.200 V (min) / 1.200 V (configured) / 1.200 V (max)` with absent parts dropped.
3. On Windows, `MinVoltage`, `ConfiguredVoltage`, and `MaxVoltage` are already in millivolts.
4. Format three decimals as CPU-X does, and keep the unit on every part rather than only the last.

## Verification

- All eight presence combinations tested through the formatter, since it is cheap and this is where bugs hide.
- Live comparison against `dmidecode -t 17` voltage lines.
- Cross-OS assertion that the Windows and Linux strings match for the same module.
