# CPU-05: Voltage label

**Section:** CPU tab · **Milestone:** M3 · **Status:** open
**Depends on:** PLT-05, CPU-11 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X prints the core voltage as `1.34 V`, taken from an MSR when the daemon is up and from hwmon otherwise. This item starts with the hwmon path so it works as a normal user, then adds the MSR read. On Windows the value is genuinely unavailable, so this is one of the rows that closes as intentionally empty.

## How to do it

1. Add the hwmon path first: extend the sensor discovery to look for a voltage input whose label matches the driver’s core rail. CPU-X’s only populated rule is `zenpower` with label `SVI2_Core`; implement that and leave a table for additions.
2. Add `hwmon/in*_input` reading with a divisor of 1000, formatted `%.3f V`.
3. Add the MSR path behind `privilege.Available()`: read the voltage MSR and format with the same helper. Order matters: CPU-X prefers MSR and overwrites the hwmon value, so match that and record both in `Detail` for the log.
4. On Windows, return `StateUnavailable` with the detail `no user-mode source`. Do not read `VoltageCaps`: it is a bitfield of supported voltage ranges, not a measurement, and printing it as voltage is a wrong answer.
5. Add the forced-fallback environment variable hook from PLT-09 so the hwmon path can be exercised on a machine where the MSR works.

## Verification

- hwmon fixture per driver with the label file present and absent; assert the value and the unavailable state.
- MSR integration test reading the documented voltage MSR on a known AMD host, compared against `turbostat` or `cpu-x` output.
- `WHA_FORCE_FALLBACK=volt` on a privileged host proves the hwmon path is reachable and produces the same string.
- Windows test asserts `StateUnavailable`, and the capability matrix test from the verification plan agrees.
