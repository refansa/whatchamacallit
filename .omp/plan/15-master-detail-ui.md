# Replacing the TUI with a master-detail layout

This page is the implementation plan for layout C, master and detail. It replaces the current titled-frame interface in `internal/tui` and cuts `cmd/tui` over to the new view. The mockups under [14-component-first-ui/mockups/master-detail](14-component-first-ui/mockups/master-detail) are the visual target. MD-01 through MD-15 have landed; the implementation is complete.

## Scope

In scope:

- `cmd/tui` and everything under `internal/tui`.
- The table, detail pane, tab strip, shell, footer, help, keymap, theme, refresh, mouse, bench, and cache behavior in that interface.
- The new golden corpus and the semantic tests that replace the old frame-based parity corpus.
- Documentation that describes the TUI keymap, detail pane, and startup behavior.

Out of scope:

- `internal/render/table.go`, `tree.go`, `json.go`, and `html/`.
- `internal/collect`, `internal/model`, `internal/config`, and `cmd/flags` semantics, except where a new TUI metadata registry needs a fallback.
- Collector sources and field content.
- Issue #10, the tab shape. This plan keeps the current nine-tab order and leaves the User tab last.

## Current surface

The pre-replacement TUI was 3,730 lines including tests. It owns layout, width accounting, scrolling, keymaps, help, and terminal lifecycle.

| Area | Owner | Current behavior |
| --- | --- | --- |
| Program loop | `model.go`, `view.go` | Alternate screen, tab bar, separator, viewport, footer; `View` returns a `tea.View` |
| Frames | `frame.go` | One titled box per selected frame, width from the widest label and value |
| Chrome | `chrome.go`, `footer.go` | Tab bar with `‹` and `›` overflow markers, separator, selection and scroll footer |
| Help | `help.go` | Centered bordered panel with one row per binding, composed over the content |
| Keys | `keys.go` | Four profiles: arrows, emacs, inverted-t, vim; Enter toggles the bench |
| Data | `collect.go`, `refresh.go` | Copy-on-write collection for the active tab, tab reconciliation, focus pause |
| Actions | `bench.go`, `cache.go` | Enter starts or stops the bench, `m` cycles the mode, `t` cycles the cache test |
| Tests | `parity_test.go`, `corpus_test.go`, `view_test.go`, `frame_test.go` | Fixed screens from the old layout at `100x40` and `40x16`, plus direct model tests |

The old corpus lives in `internal/tui/testdata/parity`. It pins the titled-frame layout and cannot survive this change.

## Target architecture

```text
cmd/tui/tui.go                 flags, config, startup, tea.NewProgram
internal/tui/
  model.go                     Model, initial state, tab reconciliation
  update.go                    key, mouse, resize, refresh, runner messages
  layout.go                    shell and body rectangles, breakpoint, detail state
  shell.go                     outer frame, header, separator, body, footer
  table.go                     table rows, section rows, field references, cursor rules
  masterdetail.go              wide and narrow view composition
  detail.go                    detail pane and narrow overlay
  detailmeta.go                source, read path, and description lookup
  chrome.go                    top tab strip, hit testing, active marker
  footer.go                    key hints and scroll position
  help.go                      help overlay for the new keymap
  keys.go                      one stock keymap
  theme.go                     shell, table, detail, footer, help styles
  collect.go                   copy-on-write collection and tab mapping
  refresh.go                   ticker and focus pause
  bench.go                     bench toggle and cadence
  cache.go                     cache test cycle
  testdata/master-detail/      new golden corpus
```

The old `frame.go`, old `view.go` body, old `chrome.go` tab bar, and the old parity corpus stay in place until `MD-14`. New files are tested directly before the cutover, so the running interface keeps compiling.

```mermaid
flowchart LR
  C[cmd/tui] --> P[tea.Program]
  P --> U[Model.Update]
  U -->|tea.Cmd| K[collect / bench / refresh]
  K -->|message| U
  U --> V[masterdetail view]
  V --> T[tea.View]
  T --> S[terminal]
  U --> D[model.Data]
  V --> D
```

Message contracts:

| Message | Producer | Effect |
| --- | --- | --- |
| `tea.WindowSizeMsg` | Bubble Tea | Set width and height, recompute the shell and body rectangles, rebuild the table, clamp the cursor |
| `tea.KeyPressMsg` | Bubble Tea | Switch tabs, move the table cursor, page, toggle detail, run actions, toggle help, quit |
| `tea.MouseWheelMsg` | Bubble Tea, mouse mode on | Scroll the table or the detail overlay |
| `tea.MouseClickMsg` | Bubble Tea, mouse mode on | Hit-test the top tabs and table rows |
| `refreshMsg` | `tea.Tick` | Collect the active tab on a copy of `Data` |
| `collectedMsg` | collector command | Replace the data, rebuild the table, restore the selected field |
| `benchStoppedMsg` | stop command | Clear the pending state after `Stop` returns |
| `tea.FocusMsg`, `tea.BlurMsg` | Bubble Tea, focus reporting on | Resume or pause the refresh ticker |

## Layout math

The shell is one outer border, one header row, one separator, the body, one footer row, and the bottom border. At `100x40` the body is 35 rows and 96 columns.

- The body starts with the top tab strip, one row high. The remaining 34 rows hold the table and detail pane.
- At 90 body columns or wider, the table is 54 columns, the gap is one column, and the detail pane takes the rest. At 100 columns the detail pane is 41 columns.
- Below 90 body columns, the table takes the full body width and the detail pane is hidden. `enter` opens it as a centered overlay.
- The table owns its header and row viewport. The detail pane is a bordered panel with the same height as the table.
- Section rows are table rows. The cursor skips them and lands on the next or previous field row.
- The header shows the active tab on the left and the clock on the right. There is no live or health label.

The table width is fixed at 54 columns so the field and value columns keep the mockup proportions. If the detail pane is hidden, the table expands to the body width. The detail pane width is `bodyWidth - 55`.

## Metadata for the detail pane

The detail pane shows the field, value, state, source, read path, confidence, and a short description. The current model carries the name and value only, so this plan adds `internal/tui/detailmeta.go` rather than changing every collector.

- The registry is keyed by tab, section, and label.
- A lookup returns `Source`, `ReadPath`, and `Description`.
- Missing entries fall back to `Source = collector:<tab>`, `ReadPath = collector`, and `Description = "No description recorded."`.
- A coverage test walks the fixture and asserts every label resolves to a non-empty source and description after the fallback.
- If provenance later belongs in the data model, an extension item can move the registry into `internal/model` without changing the pane.

## Selection and data rules

The table keeps `render.SelectedFrame` filtering. Only the selected CPU type, DIMM, and GPU sections appear, matching the current TUI. The memory mockup shows two DIMMs to demonstrate section styling; the implementation shows the selected stick only.

- Table rows are rebuilt from the active tab after every collected message.
- Each selectable row maps to a stable key of tab, section, and label.
- A rebuild restores the cursor to the same key when it still exists, otherwise to the nearest earlier field, otherwise the first field.
- Section rows never become the detail selection.
- The detail pane follows the table cursor and updates on every cursor move.

## Behavior contract

| Input | Action |
| --- | --- |
| `left`, `right` | Previous or next tab |
| `up`, `down` | Previous or next field row, skipping section rows |
| `pgup`, `pgdown` | Page the table |
| `home`, `end` | First or last field row |
| `enter` | Toggle the detail pane at wide widths; open or close the overlay at narrow widths |
| `b` | Start or stop the bench |
| `m` | Cycle the bench mode |
| `t` | Cycle the cache test |
| `?` | Toggle help |
| `esc` | Close help, then the detail overlay; do not quit |
| `q`, `ctrl+c` | Quit; stop a running bench first |
| Mouse wheel | Scroll the table or detail overlay |
| Mouse click | Switch tabs from the top strip; select a table row |
| Resize | Recompute the shell, breakpoint, table width, detail width, and cursor |

The four keymap profiles are removed. The `--keymap` flag goes with them. The footer and help panel list only the new keys.

## Parity and tests

Semantic parity means the same nine tabs, the same selected frames, the same labels and values, the same three value states, the same bench and cache results, and the same refresh and focus behavior. It does not mean the same bytes.

- The old visual corpus is retired. `internal/tui/testdata/parity` is deleted at cutover.
- The new corpus lives in `internal/tui/testdata/master-detail/<size>/<tab>-<state>.txt`.
- States cover normal, detail open, help open, and the narrow detail overlay.
- A semantic test walks every tab and asserts every selected label is present in the table and every field resolves to a detail entry.
- Key, mouse, refresh, bench, and cache tests drive `Update` directly and inspect `View().Content`.
- Width tests cover ASCII, CJK, emoji, combining marks, ANSI-styled values, and a 40-column terminal.

## Milestones

- **M0, foundation:** layout state, shell primitives, detail metadata, table row model.
- **M1, layout:** wide view, narrow view and overlay, chrome and theme, single keymap.
- **M2, interaction:** table and detail input, mouse, refresh and selection preservation, bench and cache actions.
- **M3, verification:** new golden corpus and semantic tests.
- **M4, cutover:** switch the running view, remove the old layout and keymaps, update documentation, run the final ladder.

## Verification

- `gofmt -l .` is empty.
- `go build ./...` and `GOOS=windows GOARCH=amd64 go build ./...` pass.
- `go vet ./...` passes.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
- `GOMAXPROCS=2 nice -n 19 go test -race -p 1 -parallel 1 ./internal/tui -count=1` passes.
- `task lint` and `task addlicense-check` pass.
- The PTY smoke runs `go run . tui`, switches every tab, moves through section rows, opens and closes detail at `100x40` and `40x16`, opens help, runs and stops the bench, cycles the cache test, quits, and confirms the terminal is restored.
- `rg` finds no `frame.go`, old parity manifest, four keymap profiles, or `--keymap` after `MD-14`.

## Risks

- `bubbles/table` has no native section support. Section rows and cursor skipping are custom code and need direct tests.
- The detail metadata registry can drift from collector fields. The fallback keeps it safe, and the coverage test catches new labels.
- The outer shell and detail overlay add composition layers. Overlay precedence must be explicit: help over detail, and `esc` closes the top layer.
- The table cursor is not a viewport offset. Selection preservation after refresh needs a stable key, not a row index.
- Removing `--keymap` changes the command surface. The flag, help text, and README must change in the same cutover.
- The old parity corpus is large. Delete it only after the new semantic and golden tests pass.

## Work items

| ID | Item | Depends on | Milestone |
| --- | --- | --- | --- |
| MD-01 | Layout state, shell primitives, and breakpoint | - | M0 |
| MD-02 | Detail metadata registry and coverage | - | M0 |
| MD-03 | Table rows, section rows, and field mapping | MD-01 | M0 |
| MD-04 | Wide master-detail view | MD-01, MD-02, MD-03, MD-06 | M1 |
| MD-05 | Narrow layout and detail overlay | MD-04 | M1 |
| MD-06 | Shell chrome, theme, and help | MD-01, MD-07 | M1 |
| MD-07 | Single keymap and action bindings | MD-01 | M1 |
| MD-08 | Table and detail interaction | MD-03, MD-04, MD-05, MD-07 | M2 |
| MD-09 | Mouse support | MD-04, MD-05, MD-08 | M2 |
| MD-10 | Refresh and selection preservation | MD-03, MD-04, MD-08 | M2 |
| MD-11 | Bench and cache actions | MD-07, MD-08 | M2 |
| MD-12 | New golden corpus | MD-04, MD-05, MD-06, MD-07, MD-08, MD-10, MD-11 | M3 |
| MD-13 | Semantic and interaction tests | MD-03, MD-04, MD-05, MD-08, MD-10, MD-11 | M3 |
| MD-14 | Cutover and old-code removal | MD-12, MD-13 | M4 |
| MD-15 | Documentation and final verification | MD-14 | M4 |

## Decisions

- Layout C, master and detail, is the target.
- The outer shell, header, top tab strip, and footer follow the mockup.
- The breakpoint is 90 body columns.
- The detail metadata lives in the TUI registry for this cutover, with a fallback.
- The table keeps `render.SelectedFrame` filtering.
- One stock keymap replaces the four profiles; `--keymap` is removed.
- `enter` controls detail, `b` controls the bench, `m` cycles the bench mode, and `t` cycles the cache test.
- The old visual corpus is retired rather than kept as a `classic` mode.
