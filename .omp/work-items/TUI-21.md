# TUI-21: Live Bench cadence

**Section:** TUI replacement · **Milestone:** M2 · **Status:** open
**Depends on:** TUI-11, TUI-13 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The Bench tab only updates on the configured refresh tick, one second by default. A score that moves once a second is usable; a faster cadence while the benchmark runs makes the state and score readable without slowing every other tab.

## How to do it

1. Add a `benchInterval` to the model, defaulting to 250 ms and injectable for tests.
2. When a bench starts and the active tab is Bench, schedule a separate `benchTickMsg` with `tea.Tick`. On each message, collect the Bench tab, re-arm while the runner is active and the tab is Bench, and stop when either condition ends.
3. Cancel the bench cadence on tab change, on `benchStoppedMsg`, and on quit. Do not start a second cadence when one is pending.
4. Keep the normal refresh tick independent; the Bench cadence only replaces the Bench tab's collection for that interval.
5. Cap the cadence so it never runs faster than the collector can finish; a pending Bench collection suppresses the next tick.
6. Keep the score and state labels unchanged.

## Verification

- A running bench on the Bench tab receives four collections in one second with a 250 ms test interval.
- Moving to another tab stops the bench cadence; returning to Bench while active restarts it.
- Stopping the bench cancels the cadence and leaves one normal refresh pending.
- A slow fake collector does not queue a second collection while one is in flight.
- No goroutine or timer remains after quit.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes with `-race`.
