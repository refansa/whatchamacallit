# BUG-02: Freeze the Windows detail panel

**Section:** Detail panel provenance · **Milestone:** independent of parity · **Status:** done
**Depends on:** BUG-01 · **Index:** [work items](README.md)

## What this is

BUG-01 makes the pane pick Source and Read path for the platform and proves the strings in unit tests. Those tests say nothing about what a reader sees: the read path shares a 25-column value column at 100 columns, and every Windows string is longer than the Linux path it replaces. Truncation, wrapping, and frame shape are the risk, and the corpus is the only surface that freezes them.

The existing corpus pins Linux, so this item adds a second, smaller root for the Windows panel.

## How to do it

1. Give `masterCaseContent` a `platform` parameter. `TestMasterCorpus` passes `platformLinux`, so the current goldens stay put.
2. Add `testdata/master-detail-windows` with a `manifest.txt` and a runner that mirrors `TestMasterCorpus` under `platformWindows`.
3. Freeze these cases: `100x40` with the detail state for CPU, Caches, System, and Graphics, plus `40x16` with the detail and overlay states for System, which is where the Secure Boot registry key meets the narrow panel.
4. Generate the files with a temporary helper and read every one. The frame must keep its shape, and each truncated read path must still identify its source.
5. Add a scan that walks the new root and fails on `/sys`, `/proc`, `/etc`, `sysfs`, `hwmon`, or `MSR`.
6. Point the manifest-presence test at both roots, so a missing golden fails before the comparison does.

## Verification

- `TestMasterWindowsCorpus` passes against the new goldens.
- `TestWindowsCorpusHasNoLinuxPaths` fails if a Linux path reaches the Windows root.
- Changing one Windows read path makes `TestMasterWindowsCorpus` fail.
- `TestMasterCorpus` still passes with no diff, so the Linux root is untouched.
- `go test ./internal/tui -count=1`, `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.

## Risk

Six new goldens need review whenever the panel layout or a Windows source changes. That is the cost of freezing what Windows users read first. The Linux root already carries the same cost for the other platform.

## Result

`testdata/master-detail-windows` holds six goldens and its own manifest: CPU, Caches, System, and Graphics detail at 100x40, plus System detail and overlay at 40x16. `TestMasterWindowsCorpus` renders them under `platformWindows`, `TestWindowsCorpusHasNoLinuxPaths` scans the root with the manifest excluded, and `TestMasterCorpusPresent` now checks both roots. The 40x16 overlay shows `runtime` and `runtime.GOOS` without truncation, and the 100x40 CPU pane truncates the long API name at `GetLogicalProcessorInform`.
