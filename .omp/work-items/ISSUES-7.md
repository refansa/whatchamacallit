# ISSUES-7: Table renderer honors selection

**Section:** Issue follow-up · **Milestone:** M9 · **Status:** done
**Depends on:** - · **Index:** [issue #7](https://github.com/refansa/whatchamacallit/issues/7)

## What this is

`render.Table` ignores `model.Data.Selection`, so `cpu --type`, `memory --stick`, and `motherboard` print every frame while the TUI, tree, JSON, and HTML filter. `graphics` had to filter by hand. Teach the table to use `render.SelectedFrame` and delete the workaround.

Implemented: `render.NewTable` skips frames that `render.SelectedFrame` rejects, every per-tab command passes its `Selection` into the view, `cmd/memory` now applies the flag, and the `cmd/graphics` workaround is deleted.

## How to do it

1. Skip frames in `NewTable` when `!SelectedFrame(frame, d.Selection)`.
2. Pass `Selection` through the per-tab commands' view data.
3. Remove `selectedFrames` from `cmd/graphics` and cover the filtering through the table instead.

## Verification

- A table test with two cards asserts only the selected one renders.
- `whatchamacallit cpu --type 1` and `memory --stick 1` on a multi-frame fixture match the TUI.
- A table test with two cards asserts only the selected card renders.
