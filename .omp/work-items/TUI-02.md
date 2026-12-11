# TUI-02: Model, messages, and program skeleton

**Section:** TUI replacement · **Milestone:** M0 · **Status:** done
**Depends on:** TUI-01 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

This item establishes the Bubble Tea program shape: one model that owns the data, the selection, the active tab, the viewport, the help state, the keymap, and the refresh duration. It handles terminal size and quit messages, and it returns an alternate-screen view. Everything else fills this skeleton.

## How to do it

1. Define `Model` in `internal/tui/model.go` with `data *model.Data`, `collectors []model.Collector`, `selection model.Selection`, `tabs []model.Tab`, `tabIndex int`, `viewport viewport.Model`, `help help.Model`, `showHelp bool`, `keys KeyMap`, `refresh time.Duration`, `width int`, `height int`, and the command result state.
2. Implement `Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, and `View() tea.View`. Use value receivers only if the model is small; otherwise return a pointer and keep the interface satisfied.
3. Handle `tea.WindowSizeMsg` by setting width and height, resizing the viewport to `height-3`, and clamping the scroll offset. Handle `tea.KeyPressMsg` for the quit keys and leave the rest for TUI-09. Ignore unrelated messages.
4. Return `tea.NewView(content)` with `AltScreen: true`. Keep `WindowTitle`, `MouseMode`, and `ReportFocus` unset until TUI-17, TUI-20, and TUI-22.
5. Define the custom message types from the plan in `model.go`: `refreshMsg`, `collectedMsg`, `benchStoppedMsg`, and any result wrapper that carries the tab name and collector errors.
6. Add `newModel(data, collectors, selection, keymap, refresh)` so tests can build a model without starting a program.

## Verification

- A model built from fixture data returns an alternate-screen view and a non-empty content string.
- Sending `tea.WindowSizeMsg{100, 40}` sets width, height, and viewport height 37.
- `q`, `esc`, and `ctrl+c` return `tea.Quit`.
- The model satisfies `tea.Model` at compile time.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
