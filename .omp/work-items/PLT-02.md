# PLT-02: Per-field failure instead of command abort

**Section:** Platform foundations · **Milestone:** M0 · **Status:** done
**Depends on:** PLT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Today `GetSystemInfo` returns on the first error, so one failed read blanks everything. With 120 fields that is unusable: a container without `/proc/stat` would lose the CPU tab. This item introduces a collector registry where each field stands alone, and a failure marks that field unknown while the rest of the tree still fills.

## How to do it

1. Add `internal/model/collector.go` with `type Collector interface { Name() string; Fill(ctx context.Context, d *Data) error }` and `func Run(ctx context.Context, d *Data, cs []Collector) []error`. `Run` calls each collector in order and never short-circuits.
2. Document the contract on the interface: a collector may return an error, and it must still leave the fields it filled in a consistent state. The registry collects the error and continues; the caller reports it, and it never converts a returned error into an empty tab.
3. Make the per-field rule explicit in a helper, `func (v *Value) Fail(err error)`, which sets `StateUnknown` and stores `err.Error()` in `Detail` but keeps any previously set text.
4. Convert `pkg/sysinfo` to a collector per source group: OS identity, uptime, memory. The collectors live in `internal/collect` so `pkg/sysinfo` stays free of `internal/model` in its public API; `GetSystemInfo` and `SystemInfo` are deleted, since the collectors replace them and nothing else called them.
5. Add `internal/model/collector_test.go` with a collector that fails two of four labels and one that returns an error after filling everything. Assert the command-level result is exit 0 in both cases.

## Verification

- `go test ./internal/model -run TestRun` passes, including the case where every collector returns an error.
- Add a temporary env hook or build tag that makes one collector return `errors.New("boom")`; `go run . system info` must exit 0 and print the remaining rows.
- Assert `StateUnknown` is set on exactly the failed labels by walking the resulting tree in the test, not by eyeballing output.
- `go test ./...` stays green, since no user-visible output changes.
- Implemented: `TestWriteKeepsRenderingWhenACollectorFails` in `cmd/system/info` drives a failing collector through the command writer and asserts the error goes to stderr while the remaining rows still render.
