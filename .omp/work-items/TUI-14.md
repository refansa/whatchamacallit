# TUI-14: Assemble the view and wire cmd/tui

**Section:** TUI replacement · **Milestone:** M1 · **Status:** done
**Depends on:** TUI-05, TUI-06, TUI-07, TUI-08, TUI-09, TUI-10, TUI-11, TUI-12, TUI-13 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

This is the cutover of the command: the composed view and the Bubble Tea program replace the tcell screen in `cmd/tui`. The old package still compiles, but the binary no longer calls it.

## How to do it

1. Add `renderView(model) tea.View`: tab bar on row 0, separator on row 1, `viewport.View()` in the content area, footer on the last row, and the help overlay when `showHelp` is true. Set `AltScreen: true`.
2. Rewrite `cmd/tui/tui.go` to load config, apply `--refresh` and `--keymap`, resolve the selection with `flags.SelectionFromBase`, run `collect.All(&cfg)` once before the program, print collector errors to stderr, and apply `flags.ApplySelectionFrom`.
3. Build the model with the collected data, the collector slice, the clamped selection, the keymap, and the refresh duration. Resolve `default_tab` against `model.OrderedTabs`; an unknown name starts on the first tab. The nine-tab shape is fixed for this rewrite; issue #10 is out of scope.
4. Start the program with `tea.NewProgram(model, tea.WithContext(cmd.Context()))`, call `Run`, and map `tea.ErrProgramKilled` with a cancelled context to the context error so the exit code matches today.
5. Keep the existing flag names, help text, and validation: `--keymap` accepts arrows, emacs, inverted-t, and vim; `--refresh` must be at least one second; the config error path is unchanged.
6. Remove the tcell imports from `cmd/tui`; the old package keeps its own until TUI-16.

## Verification

- `go run . tui` enters the alternate screen, shows the default tab, and exits cleanly with `q`, `esc`, and `ctrl+c`.
- An unknown `default_tab` starts on CPU; a valid one starts on that tab.
- `--refresh 2` and `--keymap vim` reach the model.
- Initial collector errors print before the screen starts.
- Cancelling the command context exits with the same error mapping as today.
- `gofmt`, `go vet`, and the throttled package tests pass.
