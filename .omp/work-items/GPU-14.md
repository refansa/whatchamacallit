# GPU-14: Hide the Graphics tab when no adapter is found

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01, PLT-09 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X hides the Graphics tab entirely on a machine with no adapter it recognizes, rather than showing an empty tab. This item wires that visibility rule and the configuration switch that lets a reader turn the whole subsystem off.

## How to do it

1. Set the Graphics tab’s visibility from the adapter count at the end of collection, so a later collector cannot re-show it accidentally.
2. Honour the `WHA_DISABLE=gpu` switch from PLT-09, which forces the tab hidden regardless of count.
3. Apply the same rule to the Caches and Memory tabs, matching CPU-X’s `set_page_visibility_auto`, so the dump shape is consistent across tabs.
4. Record the reason for hiding in the log, so a reader with a GPU that was not detected can see that the tab was hidden deliberately.

Implemented as `Tab.Hidden` plus the `hide_empty_graphics` setting, default true. The collector hides the Graphics tab when detection yields no adapters, and the table, tree, JSON, and TUI tab list skip hidden tabs. Setting the key to false keeps the empty tab.

## Verification

- A model with zero adapters asserts the tab is absent from the dump and from the JSON.
- `WHA_DISABLE=gpu` with two adapters asserts the tab is absent and the reason appears in the log.
- A model with one adapter asserts the tab is present and visible.
