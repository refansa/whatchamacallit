# ISSUES-8: Report waits for background measurements

**Section:** Issue follow-up · **Milestone:** M9 · **Status:** done
**Depends on:** - · **Index:** [issue #8](https://github.com/refansa/whatchamacallit/issues/8)

## What this is

`report --dump` prints blank cache speeds because the collector measures in the background and the process exits first. Give collectors that own background work a `Wait` hook, wait in the report, and re-fill only those collectors so the snapshot carries the values.

Implemented: `model.Waiting` exposes `Wait`, `collect.Caches` implements it, and the report waits on every waiter and re-fills only those collectors before rendering.

## How to do it

1. Add `model.Waiting` with `Wait()` and implement it on `collect.Caches`.
2. In `cmd/report`, after the first fill, wait on every collector that implements it, then fill those collectors again.
3. Keep `bench` out of it; a benchmark is an explicit action, covered by ISSUES-13.

## Verification

- A test asserts the report path renders a known cache speed with a fake benchmark.
- Live `report --dump` shows non-empty Speed rows.
- `cmd/report` tests assert a waiting collector is filled twice and the final value is the measured one.
