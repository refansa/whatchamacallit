# TUI-15: Parity test suite and golden views

**Section:** TUI replacement · **Milestone:** M2 · **Status:** done
**Depends on:** TUI-14 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The existing 680-line test file is the contract for the replacement. This item ports every assertion to the new model, adds golden views from TUI-01, and covers the cases the old suite never reached, such as stale results, hidden active tabs, and display-width input.

## How to do it

1. Port each existing case: collector-to-tab mapping, every tab reachable in all four keymaps, every label present, selection skips unselected frames, help toggles and overlays, quit keys, refresh scope, frame alignment at 100 and 40 columns, scroll reveal and clamp, and chrome clipping.
2. Add a golden helper that strips ANSI with `ansi.Strip`, normalizes nothing else, and compares against `testdata/parity`. Support an update flag with the same semantics as the repository's other golden tests.
3. Add model-level tests for the new paths: stale collected results, a hidden active tab, a resize while a stop is pending, a focus change during a refresh, and a collector error during a refresh.
4. Add a width table for ASCII, CJK, emoji, combining marks, and ANSI-styled values at 100, 40, and 20 columns.
5. Add `-race` coverage for collector commands, bench stop, and cache measurement.
6. Keep a short PTY smoke script or documented manual checklist for the full program: tabs, scroll, help, bench start and stop, cache test, quit, terminal restored.

## Verification

- Every assertion from the old test file has a named counterpart in the new suite.
- The ASCII golden views match the captured corpus at 100x40 and 40x16 for all tabs, all keymaps, help open and closed, and top and bottom scroll.
- A deliberate change to a frame row or a footer label fails a golden.
- The update flag rewrites a golden once and the next run passes.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes, and the same run with `-race` passes.
- The PTY checklist is recorded and executed once.
