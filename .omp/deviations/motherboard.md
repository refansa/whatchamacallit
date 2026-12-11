# Motherboard deviations

## MB-09: chipset enumeration through the registry, not SetupDi

**Item**: MB-09, chipset vendor and model.

**Asked**: `SetupDi` enumeration on Windows, parsing `PCI\VEN_xxxx&DEV_yyyy` from the instance id.

**Shipped**: the `SYSTEM\CurrentControlSet\Enum\PCI` registry key. Vendor and device come from `HardwareID`, and the class comes from the `PCI\CC_0601` entry in `CompatibleIDs`.

**Why**: SetupDi's property API exposes registry-style properties but not the PCI class code, and the class code is the only way to tell an LPC bridge from any other PCI function. The registry value carries both pieces.

**Risk**: the Windows walk is cross-compiled only and has never run on a Windows host. The ID parsers are covered by tests that run on both platforms.

## MB-08: full distinguished name kept after the first attribute

**Item**: MB-08, EFI Platform Key subject and issuer.

**Asked**: format the row as `%s (subject) / %s (issuer)`, matching CPU-X.

**Shipped**: the parser drops the leading attribute name (`CN=`) and keeps the rest of the distinguished name, so a multi-attribute subject renders as `CN=A, O=B` without its `CN=` prefix. CPU-X takes `cut -d= -f2`, which also drops everything after a second `=`.

**Why**: `efi-readvar` prints the complete X509 name on one line. Truncating at the second `=` loses issuer detail for names that carry a country or organisation, and the loss is not visible in the row.

**Risk**: on certificates whose subject has more than one attribute the text differs from CPU-X, which reports a truncated fragment. Single-attribute names such as the common `CN=SMT PK` match exactly.

## MB-08: Windows EFI PK row is cross-compiled, never run

**Item**: MB-08, EFI Platform Key subject and issuer.

**Asked**: on Windows, return `StateUnavailable` with the detail `no user-mode access to EFI variables`, asserted by a Windows test.

**Shipped**: `pkg/efi/read_windows.go` returns `ErrUnsupported` with that text, and `internal/collect/motherboard_windows_test.go` asserts the collector row. Both packages are cross-compiled for `GOOS=windows`, but the tests have not executed on a Windows host.

**Why**: the development host runs Linux and has no Windows runtime or EFI firmware environment.

**Risk**: the Windows branch is compile-checked only. Its error text and collector mapping could still diverge from the item on a real Windows host, though the same mapping is covered at runtime by the platform-neutral `ErrUnsupported` test on Linux.
