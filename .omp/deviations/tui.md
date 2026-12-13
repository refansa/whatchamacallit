# TUI differences

## TUI-01: the dependency anchor is deps.go

**Item**: TUI-01, Charm dependency anchor.

**Asked**: create `internal/tui/doc.go` that imports the program, style, and viewport packages so `go mod tidy` retains them.

**Shipped**: `internal/tui/deps.go` with blank references to `tea.NewProgram`, `lipgloss.NewStyle`, and `viewport.New`.

**Why**: the file has no package documentation to carry, and this repository forbids comments, so a `doc.go` name would describe the wrong thing. The file is a compile-time anchor for the three imports.

**Risk**: none; the package retains the imports and the file is one short declaration.

## TUI-08: the footer is a model method

**Item**: TUI-08, footer.

**Asked**: add `renderFooter(selection, scroll, maximum, helpKey, quitKey, width, styles)`.

**Shipped**: `(*Model).footerString()` reads the selection, viewport metrics, keymap labels, width, and styles directly.

**Why**: the footer needs the viewport offset and maximum plus the resolved key labels. A method keeps those on the model and avoids threading five parameters through every call site.

**Risk**: none for rendering. The output is the same line the item describes.

## TUI-10: the help overlay uses the compositor

**Item**: TUI-10, help panel overlay.

**Asked**: compose the panel over the content with `lipgloss.NewCanvas` and a positioned `Layer`.

**Shipped**: `lipgloss.NewCompositor` with the content layer and the panel layer at the centered position. A direct canvas composition calls `Layer.Draw` with the canvas bounds and ignores the layer's `X` and `Y`, so the panel renders at the origin.

**Why**: `Canvas.Compose` is not a positioning primitive. A scratch run showed a panel with `X(5).Y(2)` rendering at `0,0`; the compositor applies the layer bounds.

**Risk**: none for the current overlay path. A future change that swaps the compositor for direct canvas composition will lose the panel position.

## TUI-13: one tick is scheduled at refresh time

**Item**: TUI-13, refresh loop.

**Asked**: re-arm the ticker after every refresh message and after `collectedMsg` handling.

**Shipped**: the ticker is re-armed when `refreshMsg` starts a collection. `collectedMsg` does not arm another tick because the next one is already pending.

**Why**: arming after `collectedMsg` as well would leave two pending ticks and double the refresh rate. A request generation in `collectedMsg` discards a result overtaken by a newer request.

**Risk**: a collection longer than the refresh interval still overlaps the next tick; the generation check discards the older result, but the collectors can briefly run concurrently.

## TUI-15: the parity corpus is read-only

**Item**: TUI-15, parity suite.

**Asked**: add a golden helper with an update flag and a checked-in PTY checklist.

**Shipped**: `TestParityCorpus` compares the new `View` output to the committed corpus with no update flag. The PTY smoke was executed once without a checked-in script, and the wide-character and ANSI width matrix is deferred to TUI-18.

**Why**: the corpus is the frozen tcell output. An update flag would let a regression rewrite its own expectation. The old implementation is deleted, so a reviewed corpus change is the only way to update it.

**Risk**: a deliberate layout change now needs a manual corpus replacement, and width regressions are covered only by the TUI-18 tests.

## TUI-17: mouse messages are handled in Update

**Item**: TUI-17, mouse support.

**Asked**: use `View.OnMouse` to hit-test the tab bar from the last render.

**Shipped**: mouse messages go through `Update`. `tabIndexAt` rebuilds the same `tabBarLayout` the renderer used and maps `X` to a tab label.

**Why**: the layout already returns hit ranges to the renderer. A second `OnMouse` closure would duplicate that mapping or add a message type.

**Risk**: none for clicks. If a future Bubble Tea release routes mouse events only through `OnMouse`, the handler has to move.

## TUI-19: narrow parity cases compare below the tab bar

**Item**: TUI-19, responsive tab bar.

**Asked**: preserve the 100-column output and change only the widths where the old bar dropped tabs.

**Shipped**: `TestParityCorpus` normalizes line 0 for widths below 100. Dedicated tests cover markers, active visibility, and hit ranges at 10, 20, and 40 columns.

**Why**: the 40x16 corpus freezes the old drop behavior, which this improvement intentionally changes.

**Risk**: narrow tab-bar regressions are covered by the responsive tests, not the corpus.

## TUI-20: background detection reads COLORFGBG

**Item**: TUI-20, adaptive theme and `NO_COLOR`.

**Asked**: call `lipgloss.HasDarkBackground` once at startup and use `LightDark`.

**Shipped**: `DetectDarkBackground` reads `COLORFGBG`, and `DetectStyles` uses `LightDark` for the light palette. The terminal query is not used.

**Why**: calling `HasDarkBackground` before `tea.NewProgram` consumed the pty's `q` in the smoke run and left the process waiting. The environment lookup has no terminal side effects.

**Risk**: terminals without `COLORFGBG` default to dark; the light palette needs the variable.

## ENHANCE-02 to ENHANCE-09: reference-style detail descriptions

**Item**: ENHANCE-02 through ENHANCE-09, detail panel descriptions.

**Asked**: each description names where the value comes from, such as a CPUID leaf, an SMBIOS record, or a sysfs or registry path, and System and User spell out the platform split.

**Shipped**: one or two sentences that define the value itself, with no collector, path, or program-internal wording. Platform differences survive only where the value changes form, such as UID becoming a SID on Windows.

**Why**: maintainer review after the batch asked for reference-style text, like the opening sentences of an encyclopedia entry, because provenance already appears in the Source and Read path lines above the description.

**Risk**: a reader who wants provenance uses those two lines. A field whose meaning depends on its source must say so in its own description.

## BUG-01: Linux system goldens change with the provenance fix

**Item**: BUG-01, platform-aware Source and Read path.

**Asked**: keep `TestMasterCorpus` passing with no golden diff.

**Shipped**: `100x40/system-normal.txt`, `100x40/system-help.txt`, and `40x16/system-overlay.txt` changed to `runtime` and `runtime.GOOS`.

**Why**: step 6 corrects `Operating System Platform` on both platforms, and that field is the first row the System tab selects, so the two instructions conflict.

**Risk**: none. The new text names the real source, `runtime.GOOS`, on both systems.

## BUG-02: Windows corpus freezes the default selected row

**Item**: BUG-02, Windows detail goldens.

**Asked**: freeze the Windows panel for CPU, Caches, System, and Graphics.

**Shipped**: six goldens that render each tab’s default row. Caches shows `Selected` (`config` / `cache_test`) and Graphics shows `Driver` (`driver` / `driver`), both shared entries, and no golden exercises `Graphics/Temperature`, the one row whose Windows value is `unavailable` / `—`.

**Why**: `masterCaseContent` moves the cursor one row and the item names tabs, not fields, so a per-field case would have meant new fixture knobs.

**Risk**: the Windows corpus guards frame shape and truncation, not the per-field Windows text. `TestDetailProvenanceByPlatform` pins those values, and `TestDetailWindowsHasNoLinuxPaths` sweeps every registry key, so a lost override still fails a test.

## BUG-01 follow-up: provenance keyed by label

**Item**: BUG-01, platform-aware Source and Read path, extended after review.

**Asked**: key each provenance entry by tab, section, and label.

**Shipped**: keys of tab and label, the same scheme the descriptions use. Every label the collectors emit has a Linux and a Windows column, and none resolves to the `collector:<tab>` fallback any more.

**Why**: the same field appears under different section names (`Caches` emits `L1 Data`, the fixture says `L1 Cache`), and generated sections such as `Stick 3` or `Card 2` can never match a static key.

**Risk**: a label that means two different things inside one tab would need a section override, and no such layer exists. None is needed today; add one rather than splitting the label text.
