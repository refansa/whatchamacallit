# TUI-08: Footer

**Section:** TUI replacement · **Milestone:** M1 · **Status:** done
**Depends on:** TUI-04, TUI-07 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The footer carries the selection, the scroll position, and the help and quit hints. It is the one line the user reads to learn where they are. This item renders it through Lip Gloss and keeps it right-aligned on wide terminals and readable on narrow ones.

## How to do it

1. Add `renderFooter(selection model.Selection, scroll, maximum int, helpKey, quitKey string, width int, styles Styles) string` in `internal/tui/chrome.go`.
2. Format the selection as `type %d  core %d  stick %d  gpu %d`, matching today's spacing.
3. Append `  scroll %d/%d` only when the maximum is greater than zero.
4. Append the help hint as `<helpKey> help  q quit`, using display labels passed in by TUI-09.
5. Right-align the hint block when `width - used > 0`, and let the line clip from the right when it is not. The footer style is faint.
6. Return exactly one line; the caller places it on the last row.

## Verification

- The footer text equals the current output for the same selection and scroll values.
- The help block is right-aligned at 100 columns and clipped without panic at 20 columns.
- The scroll segment is absent when the content fits and present with the correct maximum when it does not.
- Every displayed key label comes from the binding set, so changing a keymap changes the footer.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
