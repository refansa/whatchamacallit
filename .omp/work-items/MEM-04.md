# MEM-04: Device Locator and Bank Locator

**Section:** Memory tab · **Milestone:** M5 · **Status:** done
**Depends on:** MEM-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Where the module sits on the board, `DIMM 0` or `ChannelA-DIMM1`. Readers use it to know which slot to fill next, which is the point of listing empty slots even though empty slots get no frame here.

## How to do it

1. Read the locator string index at Type 17 offset 0x10 and the bank locator at 0x11.
2. When the bank locator is empty, render it empty rather than copying the device locator, which some firmware implies.
3. On Windows, `DeviceLocator` and `BankLabel` are the direct equivalents.
4. Keep both locators even when a board reports identical strings; do not deduplicate.

## Verification

- A fixture with distinct locators asserts both; a fixture with an empty bank asserts one empty row.
- Live comparison against `dmidecode -t 17`.
