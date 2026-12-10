# Motherboard deviations

## MB-09: chipset enumeration through the registry, not SetupDi

**Item**: MB-09, chipset vendor and model.

**Asked**: `SetupDi` enumeration on Windows, parsing `PCI\VEN_xxxx&DEV_yyyy` from the instance id.

**Shipped**: the `SYSTEM\CurrentControlSet\Enum\PCI` registry key. Vendor and device come from `HardwareID`, and the class comes from the `PCI\CC_0601` entry in `CompatibleIDs`.

**Why**: SetupDi's property API exposes registry-style properties but not the PCI class code, and the class code is the only way to tell an LPC bridge from any other PCI function. The registry value carries both pieces.

**Risk**: the Windows walk is cross-compiled only and has never run on a Windows host. The ID parsers are covered by tests that run on both platforms.
