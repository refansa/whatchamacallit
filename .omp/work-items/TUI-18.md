# TUI-18: Cell-width correctness

**Section:** TUI replacement · **Milestone:** M2 · **Status:** done
**Depends on:** TUI-05, TUI-06, TUI-07 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

A terminal cell is not a rune. The current interface counts runes for frame widths, title truncation, footer alignment, and tab overflow, so a CJK name, an emoji, or a combining mark shifts the border. This item makes display width the only unit used at every boundary.

## How to do it

1. Audit the new package for `utf8.RuneCountInString`, `len(string)`, `[]rune` slicing, and any width arithmetic that assumes one rune per cell.
2. Route every measurement through `lipgloss.Width` and every truncation through `ansi.Truncate`. Title truncation, footer right alignment, tab labels, and frame rows all use the same helpers from TUI-04.
3. Decide truncation behavior for wide glyphs at the boundary: a two-cell glyph that would cross the edge is dropped and the remaining cells are padded, with no half glyph.
4. Add fixtures with a CJK value, an emoji value, and a combining sequence, and assert that every frame row has the same display width as its top border.
5. Keep the ASCII parity corpus unchanged; add a separate wide-character golden set so the two do not mask each other.
6. Add a table test for the helpers themselves at widths 0, 1, 2, and the exact glyph width.

## Verification

- Frame top, row, and bottom lines have equal `lipgloss.Width` for CJK, emoji, and combining fixtures at 40 and 100 columns.
- No output contains a half-width fragment of a wide glyph at a boundary.
- The footer and tab bar never exceed the terminal width on the same fixtures.
- The ASCII goldens are byte-identical to the pre-change output.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
