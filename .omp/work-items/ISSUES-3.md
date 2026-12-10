# ISSUES-3: Continuous cache measurement

**Section:** Issue follow-up · **Milestone:** M3 · **Status:** done
**Depends on:** - · **Index:** [issue #3](https://github.com/refansa/whatchamacallit/issues/3)

## What this is

The Caches Speed row is measured once per process, so it never changes while the tab is open. CPU-X re-runs its bandwidth test while the tab is visible. Re-arm the measurement on a short interval, keep the previous value on screen until the new one lands, and never run two measurements at once.

Implemented: the collector re-arms the measurement when the last result is older than `Interval`, 2 seconds by default, and keeps the previous value on screen while the next one runs. A generation counter discards a result that lands after a reset or a test change.

## How to do it

1. Give `collect.Caches` a refresh interval, default 2 seconds, and track when the last measurement finished.
2. `Fill` starts a measurement when none is running and the last result is older than the interval, and leaves the landed value visible meanwhile.
3. Keep the vehicle-version rule: a result that lands after a reset is discarded.

## Verification

- A test with a 10 ms interval and a counting fake benchmark asserts at least two measurements over a short wait.
- A test asserts the row keeps the previous known value while a new measurement is in flight.
- `TestCachesRemeasuresOnInterval` asserts a second measurement starts within the interval.
