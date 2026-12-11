# TUI-16: Remove the tcell implementation and dependency

**Section:** TUI replacement · **Milestone:** M3 · **Status:** done
**Depends on:** TUI-14, TUI-15 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

Once the new program is wired and the parity suite is green, the old package and its dependency have no consumer. This item removes them and leaves one interface implementation in the tree.

## How to do it

1. Delete `internal/render/tui` including its tests and any helper that only it used.
2. Remove every remaining `tcell` import and run `go mod tidy`. Confirm `github.com/gdamore/tcell/v2` and its indirect-only dependencies drop out of `go.mod` and `go.sum`.
3. Search the tree for `tcell`, `SimulationScreen`, and `render/tui` references and update command, comment, and documentation text. The repository forbids Go comments, so remove any stale code comment mentions with the code.
4. Check the README TUI section and `docs/configuration.md` for statements about the interface that changed: keymap names, refresh, and the startup tab remain the same, so those pages should need no rewrite.
5. Record the dependency and binary-size change measured in TUI-01 against the final result.
6. Keep `internal/render` for table, tree, JSON, and HTML; those packages do not change.

## Verification

- `grep -rn tcell` returns nothing in Go files and `go mod why github.com/gdamore/tcell/v2` reports the module is not a dependency.
- `go build ./...`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, and `GOOS=linux GOARCH=arm64 go build ./...` pass.
- `task lint` and `task addlicense-check` pass.
- The throttled test suite passes after deletion.
- `go run . tui` still works and `internal/render` tests are untouched.
