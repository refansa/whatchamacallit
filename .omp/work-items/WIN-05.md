# WIN-05: Gate Linux-semantics collector tests

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** WIN-04 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

`internal/collect/graphics_test.go` asserts Linux rows while `graphics_windows_test.go` asserts the Windows ones, and both compile on Windows, so the package fails on the platform it targets. `TestCPUVoltageError` expects the injected error text, but `internal/collect/cpu.go:323` replaces it with `no user-mode source` on Windows. The helper functions the Windows file needs live in the Linux-oriented file, so the gate cannot be added without a split.

## How to do it

1. Move `graphicsCollector`, `graphicsAdapters`, and `labelMap` into `internal/collect/graphics_fixture_test.go` with no build tag.
2. Add `//go:build !windows` to the Linux assertions in `graphics_test.go`, or split the file if the helper move makes that cleaner.
3. Keep `graphics_windows_test.go` as the Windows expectation.
4. Gate `TestCPUVoltageError` the same way, or add a Windows branch that asserts `StateUnavailable` and the `no user-mode source` detail.
5. Audit the other collector tests for `runtime.GOOS` branches in `cpu.go`, `graphics.go`, and `system.go`, and gate the platform-specific expectations.

Implemented: `graphics_linux_test.go` holds `TestGraphicsFillsOneFramePerAdapter`, `TestGraphicsResizableBarDisabled`, and `TestGraphicsUnboundDriverIsUnknown`; `cpu_linux_test.go` holds `TestCPUVoltageError`. Both carry `//go:build linux`. The helpers stay in `graphics_test.go`, which remains untagged, so the Windows file still compiles against them. `GOOS=linux go vet ./internal/collect` compiles the Linux test files, and `task test` passes on Windows. A Linux host is still needed to run those three tests.

## Verification

- `go test ./internal/collect -count=1` passes on Windows and on Linux.
- `go test ./internal/collect -run 'Windows' -count=1` runs on Windows and skips on Linux.
- `GOOS=linux go vet ./internal/collect` still compiles the Linux tests.
- The Windows assertions still fail if the collector starts returning a known driver on Windows.
