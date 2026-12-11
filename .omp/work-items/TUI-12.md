# TUI-12: Cache test cycling

**Section:** TUI replacement · **Milestone:** M1 · **Status:** done
**Depends on:** TUI-03, TUI-09 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

On the Caches tab, `t` advances the cache bandwidth test and the next collection measures the new test. The Speed row reads `measuring` until the background measurement lands. The behavior is small but it exercises the collector-state and refresh path.

## How to do it

1. On the test binding, find the collector whose `Name()` maps to the active tab and implements `model.TestCycler`. Ignore the key elsewhere.
2. Call `CycleTest`. When it returns true, refresh the Caches tab immediately by returning a collect command; when false, leave the view alone.
3. Recompute the Test frame's `Selected` label through the normal `Fill` path; do not patch the label in the UI.
4. Keep the Speed row's `Unknown` value visible as an empty cell, as today; the next refresh after the measurement completes replaces it.
5. Keep the Caches measurement running across tab switches; the collector owns that state and the model must not reset it.

## Verification

- `t` on Caches changes the selected test and the next collection shows the new label.
- Moving away from Caches and back keeps the in-flight measurement and eventually shows a Speed value.
- `t` on another tab changes nothing.
- A collector whose `CycleTest` returns false leaves the model unchanged.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes with `-race`.
