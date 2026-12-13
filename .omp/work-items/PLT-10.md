# PLT-10: Levelled logging and issue diagnostics

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-02 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Once 120 fields can fail independently, silence becomes the bug. This item adds a small levelled logger, a log file option, and an issue mode that collects the version banner, the resolved configuration, every field’s state, and the failure reasons into one file a maintainer can read. It replaces CPU-X’s `--issue-fmt`.

## How to do it

1. Create `internal/logx/logx.go` with five levels: error, warn, info, debug, verbose. Default to warn on stderr; `--verbose` lowers to debug and `--debug` to verbose.
2. Give every entry a source field, so a failure reads `level=error source=pkg/hwmon msg="no temp1_input"` rather than a bare sentence.
3. Add `--log-file path`. When set, write to the file and keep stderr at warn, so a script can keep a machine-readable log.
4. Log cache measurement outcomes with source `internal/collect/caches`, including the error that a failed measurement leaves in the Speed row's detail, and include the hidden-tab reason in the diagnostics.
5. Implement issue mode on the root command: run the full collection, then write `whatchamacallit-issue-<timestamp>.txt` containing the `--version` banner, the effective config, each tab with every label and state, and the `Detail` strings. Print only the path to stdout.
6. Scrub nothing at this stage except the hostname, which CPU-X also replaces with `sensitive data`; note that decision in the help text so the reader knows why the file is shareable.

## Verification

- `go test ./internal/logx -run TestLevelFiltering` asserts a debug message is dropped at warn and kept at debug.
- A collector forced to fail appears in the log with the right `source` value and the failure text: assert on the formatted line, not only the file length.
- Issue mode on a clean machine writes one file, exits 0, and the file contains every tab heading and the string `state=unavailable` for fields Windows cannot fill.
- Running issue mode twice produces two distinct files and never overwrites an earlier capture.

## Status note

Implemented as `internal/logx`, `internal/diagnostics`, and the `--verbose`, `--debug`, `--log-file`, and `--issue` flags on the root command. The logger is process-global (`logx.Default`) rather than passed to each collector; the cache measurement logs with source `internal/collect/caches` through that global. Issue mode reuses `collect.RunAndWait` and names its file from the timestamp, appending `-1`, `-2` when a capture already exists in the same second.
