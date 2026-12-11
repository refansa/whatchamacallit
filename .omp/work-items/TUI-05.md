# TUI-05: Titled frame renderer

**Section:** TUI replacement · **Milestone:** M0 · **Status:** open
**Depends on:** TUI-04 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The frame is the only box Charm does not provide as a component: Lip Gloss borders have no title slot, and the current output prints the title inside the top border. This item owns the frame renderer and its width math, so the rest of the view can compose frames without measuring text itself.

## How to do it

1. Add `renderFrame(frame model.Frame, screenWidth int, styles Styles) string` in `internal/tui/frame.go`.
2. Compute the label column as the widest label and the value column as the widest `render.ValueText` result. The content width is label plus value plus two padding cells plus two border cells. Cap the box at `screenWidth-2` and return an empty string below the four-cell minimum.
3. Render the top line with the frame name in the border, truncated to the interior width. Render each row as `│ label  value │`, padding the value to the column width so the right border aligns. Close with the bottom line.
4. Keep `render.ValueText` as the only value formatter, so known, unknown, unavailable, and flag states stay identical to the table and tree.
5. Add `frameHeight(frame) int` for the content stack, returning labels plus two border rows.
6. Use `lipgloss.Width` and the `truncate` helper from TUI-04. Do not call `utf8.RuneCountInString`.

## Verification

- Widths 40, 60, and 100 produce a top, row, and bottom line of equal display width for every frame in the fixture.
- A title longer than the interior is truncated and does not panic.
- A frame shorter than four cells returns an empty string.
- Unknown values render blank, unavailable values render `—`, and flags render `yes` or `no`.
- The ASCII screens match the captured parity corpus after ANSI stripping.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
