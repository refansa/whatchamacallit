# ISSUES-9: Per-tab commands explain a hidden tab

**Section:** Issue follow-up · **Milestone:** M7 · **Status:** done
**Depends on:** - · **Index:** [issue #9](https://github.com/refansa/whatchamacallit/issues/9)

## What this is

The issue comment asks for a reason rather than silence when a tab is hidden: `whatchamacallit graphics` currently prints an empty table. Carry the reason on the tab and have the command say why it has nothing to show.

Implemented as the issue comment asked: `Tab.HiddenReason` carries the reason and `graphics` prints `graphics: the tab is empty because no display adapter was found` instead of an empty table.

## How to do it

1. Add `HiddenReason` to `model.Tab` and set it in the graphics collector when no adapter is found.
2. In `cmd/graphics`, when the tab is hidden, print `graphics: the tab is empty because <reason>` and exit 0.
3. Keep renderers skipping hidden tabs unchanged.

## Verification

- A command test asserts the message for a hidden tab and no table output.
- The TUI and report still omit the tab.
- A command test asserts the message and the absence of table output for a hidden tab.
