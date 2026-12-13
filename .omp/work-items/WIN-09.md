# WIN-09: One degradation policy and detail in reports

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** WIN-01, WIN-02 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

Failure rendering differs per collector. `memory` prints only the error and no table, `motherboard` prints empty boxes, `graphics` prints `—` with reasons, and a failed CPU temperature prints a blank cell. `--json` drops the `Detail` field, so a report cannot say why a row is missing. `--dump` has no marker that separates a failed read from a platform gap, and the TUI detail pane also omits `Value.Detail`.

## How to do it

1. Write the policy down and apply it: `Unavailable` for a platform or source that does not exist, `Unknown` for a read that failed on this run, `Known` otherwise.
2. Make `internal/collect/memory.go` fill the tab with unavailable rows before returning the error, using the existing `fillUnavailableMemory` path.
3. Add `Detail` to the JSON label object as `detail,omitempty`, and update the golden report.
4. Render `Unknown` as `?` in `internal/render/tree.go` and the table path, keep `Unavailable` as `—`, and update the render and TUI goldens deliberately.
5. Add a `Detail` line to `renderMasterDetailPanel` in `internal/tui/masterdetail.go` when the value carries one.

Implemented: `Unknown` renders `?` and `Unavailable` renders `—` in the tree, table, and HTML. JSON labels carry `detail,omitempty`, a failed memory read fills `—` rows before returning the error, and the TUI detail pane adds a `Detail` line. The policy is written in [docs/degradation.md](../../docs/degradation.md). The render, HTML, and JSON goldens were regenerated; the TUI corpus is unchanged.

## Verification

- A failing memory read prints the Memory tab with `—` rows and the error.
- `go run . report --json` includes `detail` for a failed row.
- `go run . report --dump` shows `?` for a failed read and `—` for a platform gap.
- The TUI detail pane shows the reason for a failed row.
- The render and TUI goldens are updated by hand and the corpus test passes.
