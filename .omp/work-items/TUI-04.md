# TUI-04: Lip Gloss theme and style set

**Section:** TUI replacement · **Milestone:** M0 · **Status:** open
**Depends on:** TUI-02 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

One style set replaces the scattered `tcell.StyleDefault` calls. The default must reproduce today's output: plain labels, values, frame borders, and help text; faint separator and footer; reverse active tab. Adaptive colors and `NO_COLOR` come later in TUI-20.

## How to do it

1. Define `Styles` in `internal/tui/theme.go` with fields for the tab bar item, active tab, separator, frame border, frame title, label, value, footer, help border, and help text.
2. Build the default with `lipgloss.NewStyle()`, `Faint(true)` for the separator and footer, `Reverse(true)` for the active tab, and no color for labels and values. Keep frame borders and titles plain.
3. Expose `DefaultStyles()` and allow tests to inject a `Styles` value. Do not read the environment in this item.
4. Add helpers `styleWidth` and `truncate` that wrap `lipgloss.Width` and `ansi.Truncate`, so no caller counts runes.
5. Document the style intent in the plan and keep the implementation free of Go comments per the repository rule.

## Verification

- Rendering a footer with `DefaultStyles` produces a faint SGR sequence and the same visible text as today.
- The active tab is reversed and every other style is plain.
- `Styles` is injectable, and a test with a no-color style set produces no escape sequences.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
