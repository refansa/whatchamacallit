# ISSUES-12: Memory skips empty DMI strings

**Section:** Issue follow-up · **Milestone:** M5 · **Status:** done
**Depends on:** - · **Index:** [issue #12](https://github.com/refansa/whatchamacallit/issues/12)

## What this is

Memory renders Manufacturer, Part Number, Device Locator, and Bank Locator as blank rows when the firmware string is empty. CPU-X skips those labels. Omit the label instead of writing an empty known value.

Implemented: `appendText` omits Manufacturer, Part Number, Device Locator, and Bank Locator when the firmware string is empty; numeric rows stay.

## How to do it

1. Build the DIMM label slice conditionally, appending a label only when its string is non-empty.
2. Keep Size, Rank, Speed, and Voltage always present.
3. Update the tests that index labels positionally to look them up by name.

## Verification

- A fixture with an empty manufacturer and part number asserts those labels are absent, not blank.
- A full fixture still asserts every label.
- A fixture with blanked strings asserts those labels are absent and Size still renders.
