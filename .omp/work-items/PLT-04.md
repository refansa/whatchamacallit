# PLT-04: Tabs hold many frames, not one

**Section:** Platform foundations · **Milestone:** M0 · **Status:** done
**Depends on:** PLT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

A machine can have two DIMMs, a discrete and an integrated GPU, and an Intel part with performance and efficiency cores. CPU-X represents each as a vector and builds one frame per entry. This item makes the model and the renderer support that shape, and adds the naming convention (`DIMM 1`, `Card 0`, `#0 performance`) plus the selected index that later items rely on.

## How to do it

1. Change `Tab.Frames` semantics in `internal/model`: a tab owns `Frames []Frame`, and every frame carries `Index int` and `Kind string` (`"cpu-type"`, `"dimm"`, `"card"`). `Kind` exists so selection flags can validate against the right collection without string matching on names.
2. Add `model.Selection{Type, Core, Stick, GPU int}` on `Data`, with `-1` meaning not set. Keep the defaults at zero in the model and clamp them in the selection item (PLT-06), not here.
3. Update `internal/render/table.go` to iterate frames instead of assuming one, inserting the existing blank-line separator between frames within a tab as well as between tabs.
4. Add the naming helpers `model.DIMMFrame(i int, labels []Label)`, `model.CardFrame(i int, ...)`, and `model.CPUTypeFrame(i int, purpose string, ...)`, so name spelling is decided once. CPU-X uses `Stick %u`, `Card %u`, and `#%u %s`; match those.
5. Add a render test with a tab of two DIMM frames and a tab of two card frames.
6. Implemented: `Frame` carries `Index`, `Kind`, and the three naming helpers; `Data.Selection` exists with zero defaults and no clamping; the table titles a frame as `tab: frame` whenever the names differ, so a single distinct frame keeps its instance name.

## Verification

- `go test ./internal/render -run TestMultipleFrames` passes and asserts both frame headings appear in order.
- A model built with one tab and zero frames renders nothing for that tab and does not panic. Assert this explicitly.
- Selection indexes that exceed the frame count return the index unchanged from the model layer; clamping is deferred to PLT-06 and tested there.
- No existing golden file changes, because the current command has one frame per tab.
