# Replacing the TUI with the Charm stack

This page is the plan for a from-scratch replacement of the full-screen interface with Bubble Tea, Lip Gloss, and Bubbles. It fixes the target architecture, the parity definition, the improvements worth taking while the rewrite is open, and the work items that carry it. No code is written under this plan yet.

The current interface is 1,523 lines: 752 lines across `internal/render/tui/tui.go`, `draw.go`, and `keymap.go`, 680 lines of tests, and 91 lines in `cmd/tui`. It works, but it owns layout math, width accounting, scroll clipping, key decoding, help text, and terminal lifecycle by hand. The width bug visible in the Memory table has the same origin as the TUI's use of `utf8.RuneCountInString`: a terminal cell is not a rune.

## Scope

In scope:

- `cmd/tui` and everything under `internal/render/tui`.
- The dependency change from `github.com/gdamore/tcell/v2` to the three Charm modules.
- The behavior the existing TUI tests pin, plus the six improvements listed below.
- Documentation that describes the TUI flag, keymaps, refresh, and startup tab.

Out of scope:

- `internal/render/table.go`, `tree.go`, `json.go`, and `html/`.
- `internal/collect`, `internal/model`, `internal/config`, and `cmd/flags` semantics.
- Collector sources, thresholds, and field content.
- The CPU-X parity work in `09-work-breakdown.md`. `PLT-08` and `PLT-13` stay done as history; this plan consumes their behavior as the baseline.

## Deferred decision

The rewrite keeps the current nine-tab shape, with User as the ninth tab. Issue #10 changes that shape and is deferred until after the TUI cutover; TUI-06 and TUI-14 proceed against the current order.

## What the current TUI does

| Area | Current behavior |
| --- | --- |
| Startup | `collect.All` runs synchronously, errors print to stderr, then the terminal starts. `--refresh` overrides `refresh_seconds`; `--keymap` selects one of four maps; `default_tab` picks the first tab; selection comes from config and flags. |
| Screen | Alternate screen, tab bar on row 0, a full-width `─` separator on row 1, content from row 2, footer on the last row. |
| Tabs | `model.OrderedTabs` fixes the order CPU, Caches, Motherboard, Memory, System, Graphics, Bench, About, then appends User. Hidden tabs are skipped. The active tab is reversed. A tab that does not fit is not drawn, and the rest are dropped. |
| Frames | One box per selected frame: `┌ title ───┐`, `│ label  value │`, `└───┘`. Width is the widest label plus the widest value plus padding, capped at the screen minus two. Labels and values are plain; unavailable is `—`, unknown is empty, flags are `yes`/`no`. |
| Scrolling | A row offset clipped to the content viewport. Up and Down move half a viewport, Home and End go to the extremes, the footer shows `scroll X/Y`, the offset clamps at the bottom, and switching tabs resets it. |
| Footer | `type N  core N  stick N  gpu N`, the scroll position when there is one, then the help key, `help`, and `q quit`, right-aligned when the width allows. It is dim. |
| Help | A centered bordered panel titled ` Help ` with one line per binding, drawn over the content, toggled by the keymap's help key. It is plain text. |
| Keys | Four maps: arrows, emacs, inverted-t, vim. Left/Right change tab, Up/Down scroll, Home/End jump, Enter toggles the Bench runner, `m` cycles the bench mode, `t` cycles the cache test, the help key toggles help, and `q`, `Esc`, `Ctrl-C` quit. |
| Refresh | A ticker re-runs only the collectors mapped to the active tab, sequentially, and recomputes the visible tab list. Collector errors are discarded. |
| Bench | Enter starts or stops the controller. Stop blocks until workers exit. `m` cycles Fast and Slow, and is ignored while a run is active. |
| Caches | `t` advances the cache test, the next refresh measures it, and the Speed row shows `measuring` until the result lands. |
| Testing | `tcell.SimulationScreen` at fixed sizes, injected keys, and cell-dump assertions. |

## Charm assessment

Researched against the current modules: Bubble Tea v2.3.0, Lip Gloss v2.1.1, Bubbles v2.2.2. Pin the latest patch at implementation time.

| Library | Import path | What it gives this project |
| --- | --- | --- |
| Bubble Tea | `charm.land/bubbletea/v2` | The program loop: `Model` with `Init`, `Update`, `View`; `Cmd` and `Msg`; `Batch`, `Sequence`, `Tick`, `Every`; `WithContext`; `Program.Send`; `View` fields for alternate screen, mouse mode, window title, focus reporting, keyboard enhancements, cursor, images, and program status; the Cursed Renderer, which diffs cells and supports synchronized output |
| Lip Gloss | `charm.land/lipgloss/v2` | ANSI-aware measurement (`Width`, `Height`, `Size`); styles with foreground, background, bold, faint, reverse, underline, padding, margin, width, height, max width, alignment, and borders; `JoinHorizontal`, `JoinVertical`, `Place`; `Canvas`, `Layer`, and `Compositor` for overlay composition; color downsampling and light/dark helpers |
| Bubbles | `charm.land/bubbles/v2` | `viewport` with content, `YOffset`, `TotalLineCount`, `VisibleLineCount`, `HalfPageUp/Down`, `GotoTop/Bottom`, scroll percentage, and mouse wheel; `key.Binding` with `Matches` and help metadata; `help.Model` with `ShortHelpView` and `FullHelpView`; optional table, list, textinput, textarea, paginator, progress, and spinner |

The pieces that map directly:

- The tab bar, separator, frame rows, footer, and help panel become styled strings composed with Lip Gloss.
- Scroll clipping, half-page movement, Home/End, and the scroll position become a Bubbles `viewport`.
- The four keymaps become four sets of `key.Binding`, with the same key strings and display labels.
- The help panel becomes binding-derived rows, with Bubbles `help.Model` available for the short form, so the panel cannot drift from the real keys.
- The custom event loop becomes `Model.Update`, and the ticker becomes `tea.Tick` or `tea.Every` re-armed from `Update`.
- The `tcell.Screen` lifecycle, alternate screen, resize, and restore become `tea.NewProgram` with a `tea.View`, `WindowSizeMsg`, and `WithContext`.

The pieces Charm does not remove:

- A titled border. Lip Gloss borders have no title field, and the current frames print the title inside the top border. A small frame helper remains; it uses `lipgloss.Width` and `ansi.Truncate` so its math is correct.
- Tab semantics. Ordering, hidden tabs, selection filtering, and the collector-to-tab mapping stay in this repository.
- Collector concurrency. Collectors mutate `model.Data` and some block (`Bench.Stop`, `Caches.Measure`). The program loop must move those calls into commands and keep `Update` non-blocking.
- Parity tests. `SimulationScreen` disappears; the replacement test surface is the rendered `tea.View.Content` string and the model state.

Bubble Tea does not sit on tcell. The replacement removes tcell entirely; the table, tree, JSON, and HTML renderers keep their own code and do not depend on it.

## Target architecture

```text
cmd/tui/tui.go                 flags, config, startup, tea.NewProgram
internal/tui/
  model.go                     Model, messages, initial state, tab reconciliation
  update.go                    key, window size, mouse, refresh, runner messages
  view.go                      tea.View composition and screen chrome
  collect.go                   copy-on-write Data, collector commands, tab mapping
  keys.go                      four keymaps as key.Binding sets, label mapping
  theme.go                     Lip Gloss styles, color profile handling
  frame.go                     titled frame renderer and value formatting
  chrome.go                    tab bar, separator, footer
  help.go                      help model and overlay composition
  testdata/                    parity corpus captured from the current TUI
```

The data flow:

```mermaid
flowchart LR
  C[cmd/tui] --> P[tea.Program]
  P --> U[Model.Update]
  U -->|tea.Cmd| K[collect / bench / refresh]
  K -->|message| U
  U --> V[Model.View]
  V --> T[tea.View]
  T --> S[terminal]
  U --> D[model.Data]
  V --> D
```

Message contracts:

| Message | Producer | Effect |
| --- | --- | --- |
| `tea.WindowSizeMsg` | Bubble Tea | Set width and height, resize the viewport, clamp scroll |
| `tea.KeyPressMsg` | Bubble Tea | Match bindings, change tab, scroll, toggle help, quit, start or stop the Bench runner, cycle the bench mode or cache test |
| `tea.MouseWheelMsg` | Bubble Tea, when mouse mode is on | Forward to the viewport |
| `tea.MouseClickMsg` | Bubble Tea, when mouse mode is on | Hit-test the tab bar and switch tabs |
| `refreshMsg` | `tea.Tick` | Run the active tab's collectors on a copy of `Data` |
| `collectedMsg` | collector command | Replace the copy in the model, recompute tabs, clamp the active tab and scroll |
| `benchStoppedMsg` | stop command | Clear the pending state after `Stop` returns |
| `tea.FocusMsg`, `tea.BlurMsg` | Bubble Tea, when focus reporting is on | Resume or pause the refresh ticker |

Concurrency rules:

- `Update` never calls a collector, `Bench.Stop`, or `Caches.Wait`. Those run in commands.
- A command receives a deep copy of `model.Data` plus the collector list, runs `model.Run` on the copy, and returns the copy. `Update` replaces the live data when the message arrives.
- Collectors themselves are long-lived and stateful; the copy carries `Data`, not the collector values. `Caches` measurement state and the `Bench` controller survive refreshes.
- The model owns `Selection`, `default_tab`, `refresh`, and the collector-to-tab mapping.
- On quit, the program cancels pending commands through `tea.WithContext`; a running Bench is stopped before exit so the goroutine does not outlive the process.

Layout math:

- Chrome is three rows: tab bar, separator, footer.
- Viewport height is `screenHeight - 3`; width is the screen width.
- Frame content begins at column 1 (one-cell left margin), matching the current layout.
- A frame's box width is `min(labelWidth + valueWidth + 2 + 2, screenWidth - 2)`, with a minimum of 4; the title is truncated to the interior width.
- Content is the stack of selected frames with one blank row between frames.

Rendering:

- `Model.View` returns `tea.View` with `AltScreen: true`, `Content` from the composed string, and later `WindowTitle`, `MouseMode`, and `ReportFocus`.
- The help panel is composed with `lipgloss.NewCanvas(width, height)` and a `lipgloss.NewLayer(panel).X(x).Y(y).Z(1)`, then `Canvas.Render()`.
- Values use `render.ValueText`, so the three states stay identical to the table and tree renderers.
- Frame and tab widths use `lipgloss.Width`; truncation uses `ansi.Truncate` from `github.com/charmbracelet/x/ansi`.

## Parity matrix

| Current behavior | New owner |
| --- | --- |
| Alternate screen, terminal restore, context cancellation | TUI-02, TUI-14 |
| Startup collection and selection clamping | TUI-14 |
| Tab order, hidden tabs, User last, active tab | TUI-06, TUI-13 |
| Tab overflow drops later tabs | TUI-06 (parity), TUI-19 (improvement) |
| Separator and screen chrome | TUI-06 |
| Frame title, border, label/value padding, three value states | TUI-05 |
| Frame width cap and minimum width | TUI-05 |
| Scroll offset, half-page step, Home/End, clamp, tab reset | TUI-07 |
| Clip to the content viewport, never over chrome | TUI-07 |
| Footer selection, scroll text, help and quit labels | TUI-08 |
| Four keymaps, key matching, quit keys | TUI-09 |
| Help panel, overlay, toggle, small-screen clamp | TUI-10 |
| Bench toggle, mode cycle, other-tab ignore | TUI-11 |
| Cache test cycle and measuring state | TUI-12 |
| Refresh ticker, active-tab collectors, tab recompute | TUI-13 |
| `--refresh`, `refresh_seconds`, `--keymap`, `default_tab` | TUI-09, TUI-13, TUI-14 |
| Selection frame filtering | TUI-07, TUI-14 |
| Resize | TUI-02, TUI-07 |
| Initial collector errors on stderr | TUI-14 |
| Existing TUI test assertions | TUI-15 |
| tcell dependency and old package removal | TUI-16 |

## Improvements

These are additive and should be scheduled after the parity items. Each has a work item.

1. **Cell-width correctness.** Replace rune counting with `lipgloss.Width` and `ansi.Truncate` so wide characters, combining marks, emoji, and ANSI styling do not shift borders. This also lets the frame helper and the table renderer share one measurement rule later.
2. **Mouse support.** Wheel scroll through the viewport and click a tab to switch. Bubble Tea v2 provides the events and the declarative mouse mode; the tab bar can hit-test from last render geometry with `View.OnMouse`.
3. **Responsive tab bar.** At narrow widths the current bar silently drops tabs even though the keys still reach them. Show ellipsis or a compact form that keeps the active tab visible, and document the width threshold.
4. **Adaptive theme and `NO_COLOR`.** Keep the current palette as the default, then honor `NO_COLOR` and light/dark terminals through `lipgloss.HasDarkBackground` and `lipgloss.LightDark`. Today the TUI ignores `NO_COLOR` while the table renderer honors its own flag.
5. **Live Bench cadence.** While a benchmark is active, refresh the Bench tab faster than `refresh_seconds` (for example every 250 ms) so the score moves, and return to the configured interval when it stops.
6. **Terminal integration.** Set the window title to the active tab and pause refreshes while the terminal is unfocused with `ReportFocus`, then refresh once on focus. This avoids probing hardware behind a hidden window.

Considered but not scheduled: row selection with a detail pane for `Value.Detail`, search/filter over labels, clipboard export of the dump, and a `keymap` settings key. The first two change interaction semantics rather than parity; the third duplicates the existing flag; all can be added later without changing this architecture.

## Milestones

- **M0, foundation:** dependencies, parity corpus, model skeleton, collector commands, styles, frame, tab bar.
- **M1, parity:** viewport, footer, keymaps, help, bench, caches, refresh loop, program wiring.
- **M2, verification and improvements:** parity suite, mouse, width, responsive tabs, theme, live bench, terminal integration.
- **M3, cutover:** switch `cmd/tui`, delete the old package, remove tcell, update docs.

The old package stays in place until TUI-14 switches the command; TUI-16 deletes it only after TUI-15 proves parity. No release ships both implementations.

## Verification

- Capture the current rendered screens before deletion: 100x40 and 40x16, every tab, help open and closed, top and bottom scroll, and all four keymaps. Strip ANSI and compare the new views. Documented improvements are the only allowed differences.
- Port every assertion in `internal/render/tui/tui_test.go`: tab mapping, cache cycle, bench toggle and mode, other-tab ignore, unknown keymap, every tab reachable, every label present, selection filtering, help overlay, quit keys, refresh scope, frame alignment, scroll reveal and clamp, chrome clipping.
- New model tests drive `Update` directly and inspect `View().Content`; no simulation screen and no real terminal.
- Width matrix: ASCII, CJK, emoji, combining marks, ANSI-styled labels, and a 20-column terminal.
- Concurrency: commands run under `-race`; `Update` never blocks; a Bench stop finishes before quit.
- Program smoke: run `go run . tui` in a PTY, switch tabs, scroll, open help, run and stop Bench, cycle the cache test, quit, and confirm the terminal is restored.
- Repository ladder: `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, throttled `go test`, `task lint`, `task addlicense-check`, `gofmt -l .`.

## Risks

- Bubble Tea v2 is new (February 2026). Pin exact versions and keep the program options behind the model so a patch upgrade is contained.
- A string-based view is a different performance profile from a cell buffer. The Cursed Renderer diffs, but a full recomposition each tick costs allocations; measure the fixture view and the tallest tab before calling it done.
- Copy-on-write `Data` must be deep enough to avoid races on frame and label slices while a command runs.
- Collector commands can outlive a tab switch. Tag each result with the tab it was collected for; discard stale results.
- Key names differ between tcell and Bubble Tea (`esc`, `enter`, `ctrl+c`, rune keys). The display-label mapping must keep the footer and help text identical.
- Color handling differs. The default theme must reproduce the current faint, reverse, and plain output before adaptive colors are added.
- Dependency growth: the Charm modules pull `ultraviolet`, `colorprofile`, `x/ansi`, and a few smaller modules. The binary size and `go.mod` diff should be measured in TUI-01.
- Windows console behavior is compile-tested and PTY-tested where possible; the repository already treats Windows GUI paths as cross-compiled only.

## Work items

| ID | Item | Depends on | Milestone |
| --- | --- | --- | --- |
| TUI-01 | Add Charm dependencies and capture the parity corpus | - | M0 |
| TUI-02 | Model, messages, and program skeleton | TUI-01 | M0 |
| TUI-03 | Collector commands and copy-on-write data | TUI-02 | M0 |
| TUI-04 | Lip Gloss theme and style set | TUI-02 | M0 |
| TUI-05 | Titled frame renderer | TUI-04 | M0 |
| TUI-06 | Tab bar, separator, and chrome | TUI-04 | M0 |
| TUI-07 | Viewport, scrolling, and clipping | TUI-05, TUI-06 | M1 |
| TUI-08 | Footer | TUI-04, TUI-07 | M1 |
| TUI-09 | Four keymaps as Bubbles bindings | TUI-02 | M1 |
| TUI-10 | Help panel overlay | TUI-04, TUI-09 | M1 |
| TUI-11 | Bench start, stop, and mode | TUI-03, TUI-09 | M1 |
| TUI-12 | Cache test cycling | TUI-03, TUI-09 | M1 |
| TUI-13 | Refresh loop and tab reconciliation | TUI-03, TUI-07, TUI-09 | M1 |
| TUI-14 | Assemble the view and wire `cmd/tui` | TUI-05, TUI-06, TUI-07, TUI-08, TUI-09, TUI-10, TUI-11, TUI-12, TUI-13 | M1 |
| TUI-15 | Parity test suite and golden views | TUI-14 | M2 |
| TUI-16 | Remove the tcell implementation and dependency | TUI-14, TUI-15 | M3 |
| TUI-17 | Mouse wheel and tab clicks | TUI-07, TUI-14 | M2 |
| TUI-18 | Cell-width correctness | TUI-05, TUI-06, TUI-07 | M2 |
| TUI-19 | Responsive tab bar | TUI-06, TUI-18 | M2 |
| TUI-20 | Adaptive theme and `NO_COLOR` | TUI-04, TUI-14 | M2 |
| TUI-21 | Live Bench cadence | TUI-11, TUI-13 | M2 |
| TUI-22 | Window title and focus pause | TUI-13, TUI-14 | M2 |
