# GPU-12: Resizable BAR

**Section:** Graphics tab · **Milestone:** M7 · **Status:** open
**Depends on:** GPU-11 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

A flag that answers whether the card can see its whole VRAM, which matters for some workloads and is a common support question. It is inferred, not reported, by comparing the VRAM size against the BAR size.

## How to do it

1. Compare the largest BAR size from the PCI resource files against `gpu.Adapter.VRAM.TotalBytes`, which GPU-11 now fills, rather than reading the VRAM files again.
2. Apply CPU-X’s rule: enabled when 90 percent of the VRAM size is at or below the BAR size, disabled otherwise.
3. On Windows, use `D3D12_FEATURE_D3D12_OPTIONS` where available, or the vendor API; report unavailable when neither is reachable.
4. Render `Enabled` or `Disabled`, and leave the row empty when either input is missing rather than defaulting to disabled, which would be a false reading.

## Verification

- Two fixtures, one with a BAR larger than the VRAM and one smaller, assert both states.
- A fixture with a missing BAR asserts an empty row rather than `Disabled`.
- Live comparison with `lspci -vv | grep -i 'resizable'` on a card that reports support.
