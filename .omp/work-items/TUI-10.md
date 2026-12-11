# TUI-10: Help panel overlay

**Section:** TUI replacement · **Milestone:** M1 · **Status:** open
**Depends on:** TUI-04, TUI-09 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The help panel lists every binding and overlays the content without replacing it. Today the list is a hand-written array that can drift from the keymap. This item generates the rows from the bindings and composes the panel over the view with Lip Gloss layers.

## How to do it

1. Add `helpRows(keys KeyMap) []string` in `internal/tui/help.go`. Each row is the current human sentence plus the display label for the binding, for the eleven entries the current panel shows.
2. Render the panel with a plain border, a ` Help ` title in the top border, one space of padding, and the same width and height clamps as today: panel width is the longest row plus border and padding, panel height is the row count plus border; if the panel does not fit, skip it.
3. Compose the overlay with `lipgloss.NewCanvas(width, height)`, `lipgloss.NewLayer(content)`, and a second layer at the centered position with `Z(1)`, then render the canvas. The content underneath must remain visible around the panel.
4. Toggle `showHelp` on the help binding and leave the footer drawn after the overlay.
5. Keep the panel plain; TUI-20 handles color.
6. Use the Bubbles `help.Model` only for the short footer form if TUI-08 adopts it; the vertical panel keeps the current row shape so parity holds.

## Verification

- The panel lists the same eleven entries in the same order as today.
- Opening help keeps the underlying tab text visible around the panel and closing removes every panel row.
- A terminal too small for the panel renders no panel and does not panic.
- Every row label comes from the current `KeyMap`, so changing a binding changes the panel.
- The help text for all four maps matches the captured corpus.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
