# PLT-08: Text UI and HTML report

**Section:** Platform foundations · **Milestone:** M9 · **Status:** open
**Depends on:** PLT-07 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X ships three interfaces over one model, and the reader of this plan needs at least a terminal UI and a shareable report. This item adds a text UI with the eight tabs and the four keymaps CPU-X supports, plus a static HTML report that mirrors the dump. Both consume the model, so neither adds a data source.

## How to do it

1. Choose `github.com/gdamore/tcell/v2` for the UI. The reason is portability without cgo: a curses binding would need libncurses headers on every build host and would not cross-compile to Windows.
2. Create `internal/render/tui/tui.go` with a screen controller: tab bar from `model.Data`, one pane per tab, frame boxes drawn with the existing kind names, and a footer with the selected instance.
3. Implement the four keymaps as a table: arrows, emacs (Ctrl-B/F/P/N), inverted-T, and vim (h/j/k/l), matching CPU-X’s mapping. Selection is a single index walked by left and right; paging walks frames inside a tab.
4. Add the refresh loop with an interval from configuration, calling only the collectors that back the visible tab. Full-fidelity refresh of every tab on every tick is what makes a TUI feel slow, so scope refresh per tab.
5. Create `internal/render/html/report.go` with `html/template`, one file, inline CSS, no scripts and no external links, so the result opens offline. Add a `--html path` flag on `report`.

## Verification

- Golden test for the HTML output over a fixed model: `go test ./internal/render/html -run TestGolden` compares against `testdata/golden/report.html`.
- TUI smoke test in a PTY: run under `script -qec 'go run . tui' /dev/null` with a script that sends `q`, and assert a clean exit and the first tab’s title in the captured output. Use `tmux capture-pane` if `script` is unavailable.
- Assert every tab reachable by keymap yields the same field set as the dump for that tab, by comparing the rendered label texts to the model. This catches a pane that silently drops a frame.
- On Windows, `GOOS=windows go build ./...` still passes, since tcell is pure Go.
