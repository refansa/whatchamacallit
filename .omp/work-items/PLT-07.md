# PLT-07: Dump and JSON output

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Without structured output the tool cannot be diffed between machines, cannot feed a report, and cannot be verified against CPU-X. This item adds `--dump` in CPU-X’s tree shape and a `--json` mode, both driven by the same model, and both stable enough to use as golden files.

## How to do it

1. Create `internal/render/tree.go`. Reproduce CPU-X’s markers exactly: tab line `  >>>>>>>>>> NAME <<<<<<<<<<`, frame line `	***** NAME *****`, and label line `%16s: %s` with the value empty for `StateUnknown`.
2. Create `internal/render/json.go` using `encoding/json` over a mirror struct with explicit field names (`tab`, `frame`, `label`, `value`, `state`). Do not marshal `model.Value` directly, or the state enum turns into a number with no meaning to a consumer.
3. Expose both through a `report` command: `whatchamacallit report --dump` and `whatchamacallit report --json`. Keep `system info` as the human table so the existing command keeps its contract.
4. Add `--no-color` honouring for the tree renderer, since CPU-X colours its dump when the terminal supports it.
5. Commit golden files under `work-items`-independent test data, `internal/render/testdata/golden/dump.txt` and `report.json`, generated from a model constructed in the test.

## Verification

- `go test ./internal/render -run TestTreeGolden` and `-run TestJSONGolden` compare against the committed files and print a unified diff on mismatch.
- `go test ./internal/render -run TestUnknownRendersEmpty` asserts a `StateUnknown` label prints nothing after the colon and a `StateUnavailable` label prints a dash.
- Flag values render as `yes` or `no` in the dump, matching the terminal table, with no symbol whose width depends on the terminal.
- `jq -e . report.json` succeeds, so the output is valid JSON in one document.
- The dump of the current machine contains all eight tab headings in CPU-X order, even when a tab has no frames.
