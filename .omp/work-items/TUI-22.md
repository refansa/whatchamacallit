# TUI-22: Window title and focus pause

**Section:** TUI replacement · **Milestone:** M2 · **Status:** open
**Depends on:** TUI-13, TUI-14 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

Two terminal integration details that the current interface does not use: the window title and focus reporting. The title tells the user which tab is open when the window is behind others, and pausing refreshes while the terminal is unfocused avoids probing hardware for a screen nobody is looking at.

## How to do it

1. Set `View.WindowTitle` to `whatchamacallit: <tab>` on every render, using the active tab name.
2. Set `View.ReportFocus = true`, then handle `tea.BlurMsg` by clearing the pending refresh and `tea.FocusMsg` by refreshing once and re-arming the tick.
3. Keep a `focused` flag in the model; ignore refresh messages that arrive while unfocused and do not re-arm them.
4. Leave the bench cadence paused on blur and resume it on focus only when a run is still active on the Bench tab.
5. Treat terminals that never report focus as always focused; the zero value must be the focused state so the interface behaves as today.
6. Update the TUI documentation to mention the title and the focus behavior.

## Verification

- The view title is `whatchamacallit: CPU` on the CPU tab and follows a tab switch.
- Blur stops refreshes; a test advances several ticks while blurred and sees no collection.
- Focus triggers one immediate collection and re-arms exactly one tick.
- An active bench resumes its faster cadence on focus and not before.
- A terminal without focus reporting still refreshes on schedule.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
