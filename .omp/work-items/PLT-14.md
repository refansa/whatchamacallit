# PLT-14: Privileged helper autostart

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-05, PLT-09 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The helper and its client exist, and `cpu`, `report`, and `tui` already call the client, but `daemon_autostart` was parsed and inert. This item makes the CLI start the helper through `pkexec` by default, wait for the socket, and continue with a warning and the normal fallbacks when the prompt is cancelled, `pkexec` is missing, or the socket never appears. Setting `daemon_autostart` to `false` leaves the helper to an external start. CPU-X does the same with its `always-start-daemon` GSettings key and a Polkit-launched daemon.

## How to do it

1. Pass the socket path to `privilege.Launch`, which runs `pkexec` on the installed helper with `--socket`. Use `WHA_HELPER_SOCKET` through the existing `socketPath` helper.
2. Add `privilege.Ensure`: return immediately when the client is already available, otherwise launch, poll for the socket, and return `ErrLaunchTimeout` when it never appears. Add `HelperPath` for the installed sibling binary.
3. Add `cmd/helper.Ensure(cmd, cfg)` and wire it into the root `PersistentPreRunE` so every command runs it. The pre-run loads the configuration and falls back to defaults when the file is broken. When `daemon_autostart` is true, which is the default, and the platform is Linux, locate the helper and ensure it. Print a warning on failure and never abort the command.
4. Linux only. Windows returns `ErrUnsupported` and the command skips, because the helper has no Windows implementation.
5. Update `docs/configuration.md` and the helper README so `daemon_autostart` is no longer described as inert.

## Verification

- `TestEnsureAlreadyRunning` asserts a ready socket launches nothing.
- `TestEnsureLaunchesAndWaits` asserts a cold socket launches once and returns when ready.
- `TestEnsureLaunchError` and `TestEnsureTimeout` assert both failure paths.
- The `cmd/helper` tests assert false skips, true launches, and an error prints a warning.
- A root-level test or manual run asserts `system info`, `caches`, `memory`, and `motherboard` also pass through the startup check.
- The Windows test asserts `Ensure` and `HelperPath` return `ErrUnsupported`.
- `go test ./internal/privilege ./cmd/helper`, `go build ./...`, and the Windows cross-build pass.
- With the Polkit policy installed, the default configuration makes one prompt appear on `cpu`, `report`, or `tui`, and cancelling it prints the warning and leaves the fields on their fallbacks.
