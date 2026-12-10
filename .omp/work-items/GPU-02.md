# GPU-02: Vendor and Model

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01, MB-09 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Two rows that turn PCI IDs into names, reusing the `pci.ids` table the chipset item brought in. On Windows, WMI already provides names, but using the table keeps both OSes printing the same string for the same card.

## How to do it

1. Read `vendor` and `device` from the PCI path and look them up in the shared `pci.ids` table.
2. Prefer the table over WMI on both OSes so a card with an OEM-specific name still reports the chip name, which is what CPU-X does through `pci_lookup_name`.
3. Fall back to `Win32_VideoController.Name` on Windows and to the raw `vendor:device` hex on Linux when the table has no entry.
4. Keep the raw IDs available in the detail so the device-item row and the log can use them.

Implemented with the shared `pci.ids` table on both OSes: `pkg/gpu` reads `vendor` and `device` from sysfs, the collector looks both up, and an unknown id falls back to `0xVVVV` for the vendor and `0xVVVV:0xDDDD` for the model, with the raw pair kept in the value detail.

## Verification

- A `pci.ids` subset fixture with an AMD, an Intel, and an NVIDIA device asserts the names.
- An unknown device asserts the hex fallback on both OSes.
- Live comparison against `lspci -nn` and against `cpu-x --dump`.
