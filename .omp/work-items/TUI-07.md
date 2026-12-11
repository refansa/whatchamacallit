# TUI-07: Viewport, scrolling, and clipping

**Section:** TUI replacement · **Milestone:** M1 · **Status:** open
**Depends on:** TUI-05, TUI-06 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The current scroll implementation is an integer offset, a height calculation, and a clipping check. Bubbles `viewport` provides those mechanics, including half-page movement, bounds, the scroll position, and mouse support, so this item replaces the hand-written offset.

## How to do it

1. Build the viewport in the model with `viewport.New(viewport.WithWidth(width), viewport.WithHeight(height-3))`.
2. Compose the active tab's content as the stack of selected frames from `render.SelectedFrame`, with one blank row between frames. Feed the string to `SetContent`.
3. Recompute the content and resize the viewport on tab change, data change, width change, and height change. Reset `YOffset` to zero on a tab change, matching today.
4. Map Up and Down to `HalfPageUp` and `HalfPageDown`; Home and End to `GotoTop` and `GotoBottom`. Clamp automatically through the viewport and keep the footer values from `YOffset`, `TotalLineCount`, and `VisibleLineCount`.
5. Render `viewport.View()` in the content area. The viewport must not draw over the tab bar, separator, or footer.
6. Keep the viewport height at `screenHeight-3` and expose a helper for the footer's maximum offset.

## Verification

- A ten-frame fixture at 40x16 hides later frames at offset zero and reveals the last frame after End.
- Down moves half a viewport and never passes the bottom.
- Home returns to the top; switching tabs resets the offset to zero.
- The tab bar, separator, and footer are intact at every offset.
- Resizing from 100x40 to 40x16 clamps the offset and keeps the chrome.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
