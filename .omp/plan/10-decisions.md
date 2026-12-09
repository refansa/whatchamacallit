# Decisions

Short records of design calls that changed the plan. Each entry names the decision, why it was made, and the condition that would reopen it.

## ADR-001: Fold `internal/display` into `internal/render`

**Status:** accepted, implemented in PLT-01.

**Context.** `internal/display` predates the model. It held `Table`, `Section`, `Row`, and the ANSI drawing, with its own tests. PLT-01 then added `internal/render` as a twenty-line adapter mapping `model.Data` onto `display.Table`. That produced a boundary with exactly one consumer on each side: `render` called `display`, and `cmd/system/info` called `render`. The planned tree, JSON, and HTML renderers were to live in `render` and would not use `display` at all, so `display` would still have had one consumer after all of them shipped.

**Decision.** One package, `internal/render`. It owns the table types, the ANSI drawing, the mapping from `model.Data`, and the value formatting. `render.NewTable(d)` replaces the old `render.Table(d)`, because the type now holds the name `Table`. `internal/display` is deleted, and its tests moved into `internal/render/table_test.go`.

**Consequences.** Future formats are sibling files in `render` (`tree.go`, `json.go`, `html.go`) sharing `model.Value` formatting. There is no pass-through package and no name that stops matching its contents once JSON lands. The cost is that a caller wanting a table without a model can no longer reach one, which no caller does.

**Reopen when.** A second consumer of the table drawing appears that does not have a `model.Data` in hand, or an external consumer exists. Reintroducing the split is then a file move.

**Rule this encodes.** A package boundary needs a second consumer or a genuinely independent invariant. A boundary whose two sides each have one caller is indirection, and it should be a file until proven otherwise.

## ADR-002: Section boxes in the terminal renderer

**Status:** accepted.

**Context.** The first renderer drew a title line, a rule of `maxLen+4` dashes, and borderless rows. That rule counted the two-space indent twice, so it ended two columns past the value column, and the layout had no right edge, which made long values and short values look unrelated. The request was for a more practical table.

**Decision.** One rounded box per section. Width is computed per section as `max(labelWidth) + max(valueWidth) + 4`, raised to `len(title) + 4` when the heading is wider, so the heading always has one dash on each side. Widths use rune counts, not byte counts, and flag values measure as one column when drawn as a symbol and as the word length when colour is off. Colour stays: dim border, bold cyan heading, dim label, green or red flag.

**Consequences.** Rows in a section share a left and right edge, and the box tracks content rather than a fixed terminal width. A value longer than the terminal wraps at the terminal, not inside the box. `TestTable_Fprint_BoxLinesHaveEqualWidth` and the mixed-value test pin the invariant, and the command golden now stores the boxed layout.

**Reopen when.** Output needs a fixed maximum width, or wrapping inside the box, which would require a width cap and a wrapped-cell renderer.

## ADR-003: Own the WMI thermal query and keep go-ole

**Status:** accepted, implemented in WMI-01.

**Context.** `pkg/hwmon/temperature_windows.go` read `MSAcpi_ThermalZoneTemperature` through `github.com/yusufpapurcu/wmi`. That module is a generic WQL client with reflection decoding, a reusable client, and a deprecated `SWbemServices` wrapper. The tool uses one query and one field. The query path is a thin layer over `github.com/go-ole/go-ole`, which owns the COM, IDispatch, VARIANT, and BSTR work.

**Decision.** Implement `thermalZones` in `pkg/hwmon/wmi_windows.go` on top of go-ole, remove `yusufpapurcu/wmi`, and keep go-ole. The query stays unexported because it has one consumer. A second WMI query, such as the GPU or CPU name sources in the parity plan, should extract the session helper into `pkg/wmi` rather than adding another copy.

**Consequences.** The module graph keeps one Windows-only dependency. The WMI connection, enumeration, field decode, and cleanup are now owned in this repository. The external module's generic WQL surface is gone. The cost is that the repository now carries the COM cleanup rules, which the integration test exercises on Windows.

**Reopen when.** go-ole is abandoned, a security issue appears, or the module graph size becomes a requirement. The raw-COM alternative is recorded in [11-internal-wmi.md](11-internal-wmi.md); it is a separate plan because it replaces the COM layer, not just the WMI wrapper.
