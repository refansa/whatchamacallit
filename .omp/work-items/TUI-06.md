# TUI-06: Tab bar, separator, and chrome

**Section:** TUI replacement · **Milestone:** M0 · **Status:** done
**Depends on:** TUI-04 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The three rows around the content: the tab bar, the separator, and the space they occupy. This item reproduces the current bar exactly, including its overflow behavior, so the parity suite has a stable target before the responsive improvement in TUI-19. The nine-tab order is fixed for this rewrite; issue #10 is deferred.

## How to do it

1. Add `renderTabBar(tabs []model.Tab, active int, width int, styles Styles) string` and `renderSeparator(width int, styles Styles) string` in `internal/tui/chrome.go`.
2. Render each tab as a one-space padded label with a one-cell gap, starting at column 1, matching the current layout. Mark the active tab with the reverse style.
3. Keep the current overflow rule: stop drawing the remaining tabs when the next label would exceed the width. Leave the active tab visible where the current code already does. TUI-19 changes this rule as a deliberate improvement.
4. Skip hidden tabs before rendering; the caller passes the already-ordered visible list.
5. Render the separator as a full-width faint `─` string.
6. Add `chromeHeight` as a named constant equal to two rows.

## Verification

- A nine-tab fixture at 100 columns shows every tab, with the active one reversed.
- At 40 columns the bar stops at the same tab as the captured parity corpus.
- Hidden tabs never appear, and the User tab appears last when present.
- The separator occupies exactly the requested display width.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
