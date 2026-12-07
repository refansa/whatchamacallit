# PLT-01: Field model package

**Section:** Platform foundations · **Milestone:** M0 · **Status:** done
**Depends on:** none · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Every CPU-X field has to live somewhere before a collector can fill it. This item creates `internal/model`, the package that replaces the eleven-field `SystemInfo` struct with a tab/frame/label tree, and rewires the one working command so output does not change. The point is to land the structure without touching hardware code, so the diff stays reviewable.

## How to do it

1. Create `internal/model/model.go`. Define `State` as an integer enum with `StateKnown`, `StateUnknown`, `StateUnavailable`; `Value{Text string; State State; Kind Kind; Detail string}`; `Label{Name string; Value Value}`; `Frame{Name string; Labels []Label}`; `Tab{Name string; Frames []Frame}`; and `Data{Tabs []Tab}`.
2. Add constructors `model.Known(s string)`, `model.KnownFlag(on bool)`, `model.Unknown(detail string)`, and `model.Unavailable(detail string)` so callers never write a bare `Value`. `Detail` carries the reason, which the renderer ignores and the log uses.
3. Add `internal/render/table.go` holding `Table`, `Section`, `Row`, the ANSI drawing, and `func NewTable(d *model.Data) *Table`. The mapping stays dumb: every frame becomes a section, every label becomes a row.
4. Rewire `cmd/system/info/info.go` to build a `*model.Data` from the existing `sysinfo.GetSystemInfo` and print through `render.NewTable`. Do not change the section titles or the row order, or the golden comparison in the verification section fails.
5. Add `internal/model/model_test.go` covering the constructors and the `State` zero value. The zero value must be `StateKnown`, because a value nobody set should render as empty rather than as a system fault.

## Verification

- Capture the current output before the change: `go run . system info > /tmp/before.txt`.
- After the change, `go run . system info | diff -u /tmp/before.txt -` must print nothing. Section titles, spacing, and ANSI behaviour are all part of the contract.
- `go test ./internal/model ./internal/render ./cmd/...` passes.
- `go vet ./...` is clean and `GOOS=windows GOARCH=amd64 go build ./...` still succeeds.
- Note: the borderless layout this item preserved was later replaced by section boxes (ADR-002), and the command golden now pins the boxed output.
