# GPU-01: Card enumeration and selection

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** PLT-04, PLT-06 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The Graphics tab builds one frame per adapter and lets the reader switch between them. This item adds enumeration on both OSes, the frame construction, and the selected-card index, so every later GPU row has somewhere to write.

## How to do it

1. Add `pkg/gpu/gpu.go` with `type Adapter struct { Index int; Name, Vendor string; BusID string; Paths AdapterPaths }` and `Detect() ([]Adapter, error)`.
2. On Linux, walk `/sys/class/drm/card[0-9]*`, skip entries that are not real cards by checking for a `device` subdirectory, and resolve the PCI bus path from the symlink. Fall back to a PCI scan for class `0x030000` when DRM is absent.
3. On Windows, enumerate `Win32_VideoController` through WMI and keep entries whose `PNPDeviceID` starts with `PCI\`. Fall back to DXGI `EnumAdapters` where WMI is unavailable.
4. Attach the resolved paths to each adapter in `AdapterPaths`: `drm`, `hwmon`, `device`, and for Windows the PCI instance ID. Later items read these and never rediscover them.
5. Build frames through `model.CardFrame(i, ...)` and mark the primary adapter, which is the one attached to the boot display, so the dump can say `(primary)` as CPU-Z does.

6. Add `cmd/graphics/graphics.go` with a `graphics` Cobra command that runs the collectors backing the Graphics tab and renders only that tab through the table renderer.
7. Implemented: Linux walks `/sys/class/drm/card[0-9]*`, skips nodes without a `device` subdirectory, resolves the PCI address from the symlink, and marks the card with a `connected` connector as primary, falling back to the first adapter. Windows enumerates `pkg/pci`'s registry view and keeps class `0x030000`, so no WMI or DXGI code was needed; both OSes get friendly names from the `pci.ids` table in GPU-02. The frame carries a `Bus` row and the `(primary)` suffix, and the command filters to the selected card because the table renderer does not apply selection.

## Verification

- A fixture with one adapter and one with two, each asserting frame count and index order.
- A fixture where a DRM card has no `device` directory asserts it is skipped rather than rendered as an empty card.
- `--gpu 1` selects the second frame, proven with distinct fixture values.
- Live comparison against `lspci | grep VGA` and `Get-CimInstance Win32_VideoController`.
- `go run . graphics` renders only the Graphics tab.
