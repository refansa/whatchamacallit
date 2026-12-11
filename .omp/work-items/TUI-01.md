# TUI-01: Add Charm dependencies and capture the parity corpus

**Section:** TUI replacement · **Milestone:** M0 · **Status:** done
**Depends on:** - · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The replacement starts with the dependencies and a frozen picture of what the current interface renders. Without that picture, "near 100 percent parity" is a memory. This item adds Bubble Tea, Lip Gloss, and Bubbles, creates the new package, and captures the current screens before any of the old code changes.

## How to do it

1. Add `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2` at their current releases. Record the resolved versions in the implementation notes and keep the `go.sum` diff reviewable.
2. Create `internal/tui` with an MIT header and a `doc.go` that imports the program, style, and viewport packages so `go mod tidy` retains all three. Keep `github.com/gdamore/tcell/v2` in the module until TUI-16.
3. Build a capture test under the current `internal/render/tui` that renders fixture data with `tcell.SimulationScreen` and writes `internal/tui/testdata/parity/<case>.txt`. Cover 100x40 and 40x16, every tab, help open and closed, top and bottom scroll, and all four keymaps. Store ANSI-stripped text and keep the raw capture only if a styling assertion needs it.
4. Reuse one fixture builder for the capture and the later parity tests: CPU with a type frame, Caches, two DIMMs, two cards, System with a flag, User, Bench, About.
5. Remove the capture test after the files are written. The corpus is the durable artifact.
6. Measure the module graph and binary size before and after the dependency addition, and record both numbers in the implementation notes.

## Verification

- `go list -m all` reports the three Charm modules at the recorded versions.
- `internal/tui/testdata/parity` contains the full matrix, and a test in `internal/tui` fails when a case file is missing.
- The capture test is gone and no generator remains in the tree.
- `go build ./...` passes with both tcell and the Charm modules present.
- The binary size change is recorded and explained in the work item note.

## Result

Resolved versions: `charm.land/bubbletea/v2` v2.3.0, `charm.land/lipgloss/v2` v2.1.1, `charm.land/bubbles/v2` v2.2.2, `github.com/charmbracelet/x/ansi` v0.12.0. The module graph grew from 25 to 51 modules. The binary grew from 9,297,485 to 9,324,229 bytes, an increase of 26,744 bytes (0.29 percent).
