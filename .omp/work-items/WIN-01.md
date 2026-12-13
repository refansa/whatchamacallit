# WIN-01: Recover from a malformed SMBIOS structure

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** MB-01 · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

`pkg/dmi` stops at the first structure whose declared length overruns the next header and returns nil for the whole table. The first Windows run hit this on an AMI SMBIOS 2.8 table: type 16 at offset 1871 declares 35 bytes while the next valid header starts 25 bytes later. The result is `invalid structure length` from both `memory` and `motherboard`, no DIMM frames, no Board or BIOS rows, and no CPU bus clock.

## How to do it

1. Keep the declared length as the first attempt. When the string terminator is missing or the next header is invalid, scan forward from the formatted end for the next plausible header: type at most `0x7F`, length at least 4, and a handle that fits the sequence.
2. Resume parsing at that offset and keep the structures already decoded. Return the partial table without an error when at least one structure was recovered.
3. Keep the current error when no plausible header is found before the end, so a truncated stream still fails.
4. Add the captured table as `pkg/dmi/testdata/dmi/ami-x79.bin` and assert the Board manufacturer, the BIOS version, the processor external clock, and the DIMM count through the accessors.
5. Keep the MB-01 truncated-stream test. A resync must not turn a short buffer into a silent empty table.

Implemented: `pkg/dmi` repairs a structure whose declared length runs into the next header by shortening the previous structure until its string set and the next header agree, and it keeps the error when the stream is truncated before any structure. The captured AMI table is `pkg/dmi/testdata/dmi/ami-x79.bin`; it parses to the INTEL X79_VG5 board, BIOS 4.6.5, a 100 MHz external clock, and two 16 GB DIMMs. The repair only runs when the previous structure had no strings, so a valid string table is never reinterpreted; the choice is recorded in [the motherboard deviations](../deviations/motherboard.md).

## Verification

- The new fixture parses to a non-empty table with the expected board, BIOS, and processor rows.
- The synthetic truncated stream still returns an error.
- `go run . memory` and `go run . motherboard` print frames on the captured host.
- `go run . cpu` prints `Bus Speed` and `Multiplier`.
