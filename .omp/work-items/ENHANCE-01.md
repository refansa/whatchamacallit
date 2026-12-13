# ENHANCE-01: Tab-aware footer hints

**Section:** TUI interaction polish · **Milestone:** independent of parity · **Status:** done
**Depends on:** MD-15 · **Index:** [work items](README.md)

## What this is

The footer is the same line on every tab: `↑/↓ rows`, `Enter detail`, `b bench`, `m mode`, `t test`, `? help`, `q quit`. Three of those verbs belong to one tab. `b` and `m` reach a runner or a mode cycler only through the Bench collector, and `t` reaches a test cycler only through the Caches collector. On every other tab the key press is handled and returns no command, so the footer advertises an action the tab cannot run.

The handlers already answer the availability question per tab: `runnerForTab` and `testerForTab` filter `m.collectors` through `collectorTab`, and `cycleRunnerMode` repeats that scan inline. The footer should read the same answer, so the hint and the behavior cannot drift apart. The `?` panel stays the full key reference and is out of scope.

## How to do it

1. Add one capability lookup in `internal/tui` that answers, for the active tab, whether a `model.Runner`, a `model.ModeCycler`, and a `model.TestCycler` exist. Reuse `collectorTab` and do not key the answer on the tab name, so a collector that gains an interface lights the hint without a second edit.
2. Route `cycleRunnerMode` through that lookup, so the mode scan and the footer share one path.
3. Build the footer from an ordered list: `↑/↓ rows`, `Enter detail`, then `b bench` and `m mode` only when a runner or a mode cycler exists, `t test` only when a tester exists, then `? help` and `q quit`. Keep the three-space separator and pass the result through `alignMasterLine`, so the line still measures exactly `width`.
4. Give the renderer the answer. Either make `masterFooter` a `*Model` method or pass the three flags in from `masterDetailView`; keep the scroll and styles arguments unchanged.
5. Pass a real collector list to the corpus model in `masterCaseContent`. It passes `nil` today, so capability detection would report nothing and every tab would lose all three verbs in the corpus. `collect.All(&config.Config{})` gives the same surface production has and starts no collection.
6. Regenerate the 72 corpus files. Only the footer line moves: line 39 at 100x40 and line 14 at 40x16. The corpus has no update flag by design, so replace those lines from the reviewed view output.
7. Add one sentence to `docs/configuration.md` under “TUI keys” stating that the footer lists only the keys the current tab accepts, with `b` and `m` on Bench and `t` on Caches.

## Verification

- A per-tab table test in `masterchrome_test.go` asserts the exact footer: Bench carries `b bench` and `m mode` and no `t test`; Caches carries `t test` and neither of the other two; CPU, Motherboard, Memory, System, Graphics, About, and User carry none of the three.
- An agreement test asserts, for every tab, that the footer carries a verb exactly when the handler lookup for that verb succeeds.
- Width holds at 96 and at 40 columns: the rendered footer measures exactly `width`, and no two hints are separated by more than one gap.
- `go test ./internal/tui -count=1` passes with `TestMasterCorpus` green against the regenerated files.
- `gofmt -l .` is empty, and `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, and `task addlicense-check` pass.
- A PTY run visits CPU, Bench, and Caches and shows the footer change with the tab; the terminal restores on quit.

## Result

`masterFooter` is now a `*Model` method that joins `footerHints()` through `alignMasterLine`. The hints come from the same lookups the handlers use: `runnerForTab`, the new `modeCyclerForTab`, and `testerForTab`. `cycleRunnerMode` calls `modeCyclerForTab`, so the Bench mode and its hint share one scan. `masterCaseContent` builds its model with `collect.All(&config.Config{})`, so the corpus has the production collector surface.

`TestMasterFooter` checks all nine tabs, `TestMasterFooterMatchesCapabilities` compares each hint against its lookup, and `TestMasterFooterWidth` holds 40 columns. Sixty-eight of the seventy-two corpus files changed. The four 40x16 Bench files are byte-identical because the narrow truncation cuts inside the new `m mode` hint at the same 36 characters. The PTY smoke was not run in the implementation shell; the corpus renders the production view at 100x40 and 40x16 for every tab and state instead.
