# MEM-03: Type and Type Detail

**Section:** Memory tab · **Milestone:** M5 · **Status:** done
**Depends on:** MEM-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Two labels: the generation, `DDR4`, and the capability flags, `Synchronous Unbuffered`. Both are SMBIOS enumerations, and building the mapping table is the work.

## How to do it

1. Add `pkg/dmi/memory_enums.go` with the SMBIOS memory type table: 0x1B DDR, 0x1C DDR2, 0x1D DDR2 FB-DIMM, 0x18 DDR3, 0x1A DDR4, 0x22 DDR5, plus the older entries CPU-X knows.
2. Add the type-detail bitfield mapping, decoding the bits for other, unknown, fast-paged, static column, pseudo-static, RAMBus, synchronous, non-volatile, unbuffered, buffered, and cached, joining set bits with spaces as CPU-X does.
3. On Windows, `SMBIOSMemoryType` carries the same enumeration and `MemoryType` the same detail bits, so feed both through this table rather than writing a second one.
4. Render an unknown enum as raw hex so an unexpected value is visible rather than blank.

## Verification

- A fixture per generation asserts the exact string, including the DDR5 layout.
- A type-detail fixture with several bits set asserts the joined string and its order.
- An unknown-value fixture asserts the hex fallback.
- Cross-OS assertion that Windows and Linux produce identical strings for the same module class.
