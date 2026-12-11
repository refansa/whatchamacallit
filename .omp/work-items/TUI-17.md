# TUI-17: Mouse wheel and tab clicks

**Section:** TUI replacement · **Milestone:** M2 · **Status:** done
**Depends on:** TUI-07, TUI-14 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

Bubble Tea v2 reports mouse wheel and click events when the view enables a mouse mode. This item uses them for the two interactions that are obvious in a monitor: scrolling the tab content and switching tabs by clicking the bar.

## How to do it

1. Set `MouseMode: tea.MouseModeCellMotion` on the returned `tea.View`.
2. Enable `viewport.MouseWheelEnabled` and forward wheel messages to `viewport.Update`; keep the wheel delta at the Bubbles default.
3. Record the x range of each rendered tab during `renderTabBar` and use `View.OnMouse` to hit-test a click against those ranges. Out-of-range clicks do nothing.
4. Switch tabs through the same path as the keyboard, including the viewport reset and the refresh scheduling.
5. Keep keyboard behavior unchanged when a terminal does not report mouse events.
6. Add a small `--no-mouse` escape hatch only if the terminal needs it; the default is on.

## Verification

- A wheel-down message moves the viewport and the footer's scroll value; wheel-up reverses it.
- A click on the third tab switches to it; a click on the separator or footer does nothing.
- The click hit range follows a resize and a tab bar that dropped trailing tabs.
- The keyboard path still passes its tests with mouse enabled.
- A PTY smoke confirms wheel and click in a real terminal.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
