# TUI-19: Responsive tab bar

**Section:** TUI replacement · **Milestone:** M2 · **Status:** open
**Depends on:** TUI-06, TUI-18 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

At narrow widths the current bar stops drawing after the last tab that fits, so tabs remain reachable by keys but invisible. This item keeps the active tab visible and shows that more tabs exist.

## How to do it

1. Replace the stop-at-overflow rule in `renderTabBar` with a window around the active tab. Render as many complete tabs as fit, with a `‹` indicator on the left and a `›` indicator on the right when tabs are clipped.
2. Prefer keeping the active tab in the window; shift the window when the active tab would fall outside. If even the active label does not fit, abbreviate it with an ellipsis and keep at least one indicator.
3. Keep the existing spacing and reverse style for every rendered tab. The indicators are faint and are not click targets unless TUI-17 extends the hit ranges.
4. Keep the full keyboard navigation unchanged; the window follows the selection.
5. Add a helper that returns the visible slice and the hit ranges, so the renderer and the mouse path share one calculation.
6. Preserve the 100-column output exactly; only widths where the old bar dropped tabs change.

## Verification

- At 100 columns the bar is byte-identical to the parity corpus.
- At 40 and 20 columns the active tab is always visible, and a `›` or `‹` appears when tabs are clipped.
- Moving to the last tab shifts the window so that tab is visible.
- The rendered bar never exceeds the terminal width at 10, 20, 40, and 100 columns.
- The tab hit ranges match the labels that were actually drawn.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
