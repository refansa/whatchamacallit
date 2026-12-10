# PLT-15: Privileged DMI read

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-05, PLT-14 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The SMBIOS tables under `/sys/firmware/dmi/tables/` are mode `0400` and owned by root. `pkg/dmi` opens them directly, so the memory and motherboard collectors fail with a permission error for a normal user. The helper serves MSR, PCI configuration space, SMBus, and module loading, but it has no DMI operation. CPU-X covers this with a `dmidecode` command in its daemon. This item adds a bounded DMI read to the helper so the parser can get the raw table without running the CLI as root.

## How to do it

1. Add a `ReadDMI` verb that returns the raw `DMI` table and the `smbios_entry_point` file. Take no path argument and read only those two fixed paths, so no generic file read is exposed.
2. Cap the returned size at the SMBIOS table maximum and reject a short, oversized, or missing file.
3. Extend the protocol, the client, the backend, and the server. Keep the request and response layout in one file so both ends stay in sync.
4. The tests use a fake backend over `net.Pipe`, a valid fixture, a missing fixture, and an oversized fixture.
5. Linux only. Windows returns `ErrUnsupported` and the Windows DMI path through WMI is unaffected.
6. Implemented: the frame version is raised to 2 with a 4-byte length so one response carries the entry point and a table up to the SMBIOS limit, the request payload must be empty, and the backend opens only `/sys/firmware/dmi/tables/{smbios_entry_point,DMI}` through a bounded reader.

## Verification

- A protocol round trip returns the fixture table and entry point byte for byte.
- A backend test rejects a missing or oversized DMI file rather than returning a truncated table.
- A test asserts the verb cannot be pointed at another path.
- The Windows test asserts `ErrUnsupported`.
- `go test ./internal/privilege`, the Windows cross-build, and the privileged integration test under root pass.
