# TUI-13: Refresh loop and tab reconciliation

**Section:** TUI replacement · **Milestone:** M1 · **Status:** done
**Depends on:** TUI-03, TUI-07, TUI-09 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The ticker re-runs only the active tab's collectors, then recomputes which tabs are visible. This item owns that loop, the stale-result guard, and the case where a refresh hides the tab the user is looking at.

## How to do it

1. Schedule the first refresh in `Init` with `tea.Tick(refresh, func(time.Time) tea.Msg { return refreshMsg{} })`. Re-arm after every refresh message and after `collectedMsg` handling, so there is exactly one pending tick.
2. On `refreshMsg`, capture the current tab and start a collect command for that tab's collectors on a cloned `Data`. Do not collect a hidden or unknown tab.
3. On `collectedMsg`, discard the result when its tab no longer matches the active tab or a newer request for the same tab has started. Otherwise replace the data, rebuild `tabs` with `model.OrderedTabs`, clamp `tabIndex` to the new length, and clamp the viewport offset.
4. When the active tab became hidden, move to the same index if it still exists, otherwise the last visible tab. This closes the current index-out-of-range path.
5. Ignore collector errors after the initial run, matching today's behavior; keep them on the message for a later status line.
6. On quit, stop the pending tick by not re-arming it.

## Verification

- A counting collector for the active tab runs once per refresh; collectors for other tabs never run.
- A second tick is never scheduled twice; a test advances the model through three refresh messages and observes three collections and one pending timer each time.
- A late result for a tab the user left does not replace the data.
- Hiding the active Graphics tab moves the selection to a valid tab and the next render succeeds.
- `refresh_seconds` and `--refresh` reach the model through TUI-14 unchanged.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes with `-race`.
