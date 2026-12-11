# TUI-11: Bench start, stop, and mode

**Section:** TUI replacement · **Milestone:** M1 · **Status:** open
**Depends on:** TUI-03, TUI-09 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

Enter starts and stops the benchmark on the Bench tab, and `m` cycles Fast and Slow. The stop call waits for every worker, so it belongs in a command; a stop that blocks `Update` freezes the interface.

## How to do it

1. On the toggle binding, find the collector whose `Name()` maps to the active tab and implements `model.Runner`. Ignore the key on every other tab.
2. If the runner is idle, call `Start` and return a refresh command so the Active state reaches the pane on the next tick. If it is running, return a command that calls `Stop` and produces `benchStoppedMsg`; keep a `pendingStop` flag so a second Enter while stopping does not start a new run.
3. On the mode binding, find a `model.ModeCycler` for the active tab and call `CycleMode`. The controller already refuses a mode change while active; keep the UI state unchanged in that case.
4. On `benchStoppedMsg`, clear the pending flag, refresh the Bench tab, and leave the mode untouched.
5. On quit, stop a running bench before returning `tea.Quit`, so no worker outlives the program.
6. Keep the Bench tab's existing labels and value formatting; this item changes only the triggers and the non-blocking stop.

## Verification

- Enter on the Bench tab starts the controller and the next view shows `Active`.
- A second Enter stops it, the model clears the pending state, and the view returns to `Inactive`.
- Enter on another tab never starts the controller.
- `m` switches Fast to Slow when idle and is ignored during a run.
- The stop path runs in a command, so a slow `Stop` does not block `Update`; a test with a blocking fake runner proves the model still processes a resize message while stopping.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes with `-race`.
