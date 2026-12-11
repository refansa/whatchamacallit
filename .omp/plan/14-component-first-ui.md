# Component-first UI decision

This page records the component-first layout decision for the TUI. Layout C, master and detail, is chosen. The implementation is tracked in [15-master-detail-ui.md](15-master-detail-ui.md), and MD-01 through MD-15 have landed. The mockups cover all nine tabs at `100x40` and `40x16` under [mockups](14-component-first-ui/mockups). [behaviors.md](14-component-first-ui/behaviors.md) records the key and mouse behavior, and [style-notes.md](14-component-first-ui/style-notes.md) records the palette.

## What component-first means

The current TUI already uses Bubble Tea, Lip Gloss width measurement, Bubbles `viewport`, and `key.Binding`. A component-first layout adds `bubbles/table`; the help overlay uses `help.Model`. Charm has no stock tab bar, Lip Gloss has no border-title slot, and `bubbles/table` has no native section support. The chosen layout keeps a custom tab strip, and section labels become separator rows.

## Layout C: Master and detail

A top tab strip, a table on the left, and a detail pane on the right. The detail pane shows the selected field’s value, state, source, read path, and a short explanation. At 40 columns, the detail pane becomes an overlay opened with `enter`.

The table keeps `render.SelectedFrame` filtering: only the selected CPU type, DIMM, and GPU sections appear. The memory mockup shows two DIMMs to demonstrate section styling; the implementation shows the selected stick only.

Mockups: [master-detail](14-component-first-ui/mockups/master-detail). CPU examples: [100x40](14-component-first-ui/mockups/master-detail/100x40/cpu.txt), [40x16](14-component-first-ui/mockups/master-detail/40x16/cpu.txt).

## Rejected layouts

Layouts A, sidebar and table, and B, top tabs and table, are rejected. Their descriptions, behavior matrix, and mockups are archived in [archive/14-component-first-ui](archive/14-component-first-ui/README.md). Do not implement them.

## Behavior

[behaviors.md](14-component-first-ui/behaviors.md) gives the key and mouse matrix for the chosen layout. The short version: one stock keymap, `left` and `right` for tabs, `up` and `down` for rows, `enter` for detail, `b` for bench, `m` for mode, `t` for the cache test, `?` for help, and `esc` to close the top layer.

## What happens to the parity corpus

The old visual corpus cannot pass unchanged. The layout replaces titled frames with a table, so the layout goldens no longer apply. Keep semantic assertions for the same nine tabs, the same fields, the same three value states, the same selection, and the same bench and cache actions, then add new goldens for the chosen layout. Keeping the old corpus as a `classic` mode would mean maintaining two UIs; this plan does not recommend that.

## Recommendation

C is the chosen layout. It answers field provenance without leaving the tab, and the implementation plan is [15-master-detail-ui.md](15-master-detail-ui.md). The earlier comparison favored B for a monitoring tool; the decision overrides that recommendation because provenance is now in scope.

The implementation sequence is in [15-master-detail-ui.md](15-master-detail-ui.md). It starts with the layout foundation and ends with the cutover and final verification.

## Decisions resolved

- Layout C, master and detail, is the target.
- The component-first UI replaces the old layout; no `classic` mode stays.
- One stock keymap replaces the four profiles.
- `enter` controls detail, `b` controls the bench, `m` cycles the bench mode, and `t` cycles the cache test.
- The `Source` column is not used; the detail pane carries provenance.
- The corpus becomes semantic assertions plus master-detail goldens.

## Mockup files

The chosen layout has a `100x40` and a `40x16` directory. Each size directory contains one file per tab: `cpu.txt`, `caches.txt`, `motherboard.txt`, `memory.txt`, `system.txt`, `graphics.txt`, `bench.txt`, `about.txt`, and `user.txt`.

| Layout | Wide | Narrow |
| --- | --- | --- |
| C: master and detail | `mockups/master-detail/100x40/` | `mockups/master-detail/40x16/` |

The mockups are static text, not test assertions yet. Each file is exactly its stated size, with trailing spaces trimmed.
