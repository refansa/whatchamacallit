# TUI-03: Collector commands and copy-on-write data

**Section:** TUI replacement · **Milestone:** M0 · **Status:** open
**Depends on:** TUI-02 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

Collectors mutate `model.Data`, and one of them blocks on shutdown. This item puts every collector run behind a Bubble Tea command, working on a deep copy of the data, so `Update` never blocks and the view never reads a structure another goroutine is writing.

## How to do it

1. Add `cloneData(*model.Data) *model.Data` in `internal/tui/collect.go`. Copy the tab slice, each frame slice, each label slice, and the selection. Keep collector values out of the copy.
2. Add `collectCmd(data *model.Data, collectors []model.Collector, tab string) tea.Cmd`. The returned function runs `model.Run(context.Background(), data, collectors)` and returns a `collectedMsg` carrying the copied data, the target tab, and the errors.
3. Add `collectorsForTab(collectors []model.Collector, tab string) []model.Collector` and the `collectorTab` mapping for system, user, cpu, caches, motherboard, memory, graphics, bench, and about. Keep the mapping in this package; it is UI wiring, not collector knowledge.
4. Use `tea.Batch` when more than one group runs in a turn, and tag each result with its tab so a late result from a tab the user left is discarded in TUI-13.
5. Keep the initial full collection outside the program until TUI-14 decides the startup path; this item covers the command used by refresh and by the Bench and Caches actions.
6. Stop a collector through a command that calls `Bench.Stop` and returns `benchStoppedMsg`, so the wait never runs inside `Update`.

## Verification

- A counting collector runs once when its command is executed and its result arrives as `collectedMsg`.
- The live `Data` is unchanged while the command runs; the copy carries the mutation.
- Two collectors writing different tabs in one command do not race under `-race`.
- A model that discards a result for an inactive tab leaves the live data untouched.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes with `-race` on the new tests.
