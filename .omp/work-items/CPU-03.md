# CPU-03: Package (socket) label

**Section:** CPU tab · **Milestone:** M4 · **Status:** done
**Depends on:** MB-01, CPU-02 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The package row tells the reader which socket the CPU sits in, which is what they need to know before buying a replacement. Firmware gives this in SMBIOS Type 4, but often reports `CPU`, `Microprocessor`, or `SOCKET 0`, so CPU-X falls back to a codename-keyed socket table.

## How to do it

1. Add `Socket Designation` to the SMBIOS Type 4 parse in `pkg/dmi`, exposed as `Processor.Socket`.
2. Add `pkg/cpuid/socket.go` with the CPU-X table shape: rows keyed by codename, by brand-string substring, or by both, mapping to names like `LGA 1700` or `AM4 (PGA-1331)`. Copy the shape from `src/core/databases.h`, including the rule that a row matches when either key matches and the other is absent.
3. Implement the rejection set exactly: an empty value, or one containing `CPU`, `Microprocessor`, or `SOCKET 0`, triggers the fallback.
4. On Windows, read `Win32_Processor.SocketDesignation` through WMI. It is more often populated than the SMBIOS field, but apply the same rejection set so the two OSes agree.
5. When the fallback also misses, clear the value rather than printing a wrong socket. CPU-X warns `Your CPU socket is not present in the database`, and the warning belongs in the log.

## Verification

- DMI fixture with a real socket string renders it unchanged; a fixture with `CPU` renders the table value.
- Table test over the socket database: predecessors and successors of each generation resolve, and an unknown codename yields an empty string plus a log line.
- On a machine with a real socket, compare against `cpu-x --dump` and against `dmidecode -t 4` directly.
- Windows test with a captured WMI response, asserting the rejection set is applied identically to Linux.
- Note: the fallback table is keyed by codename, so `CPU-02` must land before this item can satisfy the table verification.
