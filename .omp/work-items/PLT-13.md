# PLT-13: TUI vertical scrolling

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-08 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The TUI stacks the selected frames from the top of the frame area and stops at the first frame that would cross the footer. A tab whose frames are taller than the terminal silently loses every frame below that point, which is now common on the CPU tab after the CPU type frames landed. This item gives the frame area a viewport with a scroll offset so every frame is reachable on any terminal size.

## How to do it

1. Add a scroll offset and a clip rectangle to `internal/render/tui`. Draw only the frames that intersect the rows between the separator and the footer, and clip every line at those edges.
2. Compute the total height of the selected frames for the current tab, clamp the offset against that height, and reset it when the tab changes.
3. Bind scroll up and scroll down to the keymap's Up and Down keys, and keep Home and End for the ends. Remove the in-TUI frame and type selection keys. CPU-X exposes selection through the four CLI flags, not a TUI keymap.
4. Show the scroll position in the footer when the tab overflows, and list the scroll keys in the help panel.

## Verification

- A unit test with more frames than the viewport asserts the first frame is visible at offset 0 and the last is not, then End reveals the last and hides the first.
- A test asserts Up and Down scroll the viewport.
- A test asserts the offset clamps at both ends and that a tab switch resets it.
- A rendered test at 40 columns and 16 rows asserts no frame line draws over the tab bar, the separator, or the footer.
- `go test ./internal/render/tui` passes, and a manual `tui` session can reach every frame of a long tab with Up, Down, Home, or End.
