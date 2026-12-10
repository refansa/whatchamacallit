# PLT-16: DMI helper fallback in the collectors

**Section:** Platform foundations · **Milestone:** M4, M5 · **Status:** done
**Depends on:** PLT-15, MEM-01, MB-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Even with the new helper verb, the collectors still open the DMI files themselves and the `memory` and `motherboard` commands never ensure the helper. This item makes `pkg/dmi` fall back to the helper when the direct read is denied and makes those two commands start the helper before collecting. The `report` and `tui` commands already ensure it, and the CPU command already does.

## How to do it

1. Split `pkg/dmi.Read` so the direct sysfs read and the parse are separate, and add a client-backed read that `Read` uses when the direct read returns a permission error and the helper is available.
2. The root `PersistentPreRunE` already ensures the helper for every command, so no per-command call is needed. Keep the DMI read behind the helper check.
3. Preserve `WHA_DISABLE=dmi`. A disabled DMI subsystem must not read the files or call the helper, and must render unavailable instead.
4. Keep the Windows implementation on WMI. The fallback is Linux only.
5. Tests cover a denied direct read with a fake client, a missing helper, and a successful parse from the helper table.
6. Implemented: `dmi.Read` keeps the entry point optional, retries only on `fs.ErrPermission`, and wraps a failed retry as `ErrHelperUnavailable` while preserving the permission cause. Both collectors render the SMBIOS rows `StateUnavailable` on that error and return nil, so the command exits 0; the motherboard collector still fills the Chipset frame because PCI is independent of DMI.

## Verification

- `memory` and `motherboard` render their SMBIOS rows as a normal user with the helper running and no permission error.
- The same two commands render unavailable, not an error, with `WHA_DISABLE=dmi`.
- A test injects a permission error and a fake client and asserts the helper table is parsed.
- A test asserts a missing helper leaves the fields unavailable rather than aborting the command.
- The `report` and `tui` DMI-backed rows use the same path, and the Windows cross-build passes.
