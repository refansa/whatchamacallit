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

## MB-01: Windows SMBIOS parse aborts the whole table

**Item**: MB-01, SMBIOS table parser and Board Manufacturer.

**Asked**: parse the SMBIOS structure stream, expose Board, BIOS, Processor, and Memory Devices, and use `GetSystemFirmwareTable` on Windows. MEM-01 also asks for `Win32_PhysicalMemory` on Windows.

**Shipped**: one strict parser with no Windows fallback. `pkg/dmi/dmi.go:75` stops at the first structure whose declared length runs into the next header, and `Parse` returns nil for the entire table.

**Why**: the first run on a Windows host found an AMI SMBIOS 2.8 table where the type 16 structure at offset 1871 (handle `0x0032`) declares 35 bytes while the next valid header (type 19, handle `0x0033`) starts at 1896. At the true length of 23 bytes the two NUL terminators sit at 1894-1895 and the stream aligns. The parser lands at 1908, reads type `0x32` with length 0, and returns `invalid structure length`. `memory` and `motherboard` both fail, and CPU Bus Speed and Multiplier lose their SMBIOS `ExternalClock`.

**Risk**: one malformed structure blanks the Motherboard and Memory tabs. The MB-01 fixture asserts a truncated stream errors, so a resync fix must keep that test and add this table as a fixture. The WMI path in MEM-01 is the fallback that was asked for and is still missing.

## MB-01: the repair shortens the previous structure instead of scanning forward

**Item**: MB-01, SMBIOS table parser, and WIN-01.

**Asked**: resynchronize when a structure length is malformed, scanning forward from the formatted end for the next plausible header.

**Shipped**: `pkg/dmi` shortens the formatted area of the previous structure instead. It walks candidate ends backward from the declared end, accepts the first one whose string set terminates and whose next header validates, and replaces the structure. It only runs when the previous structure decoded with no strings, and the original error survives when no repair is found.

**Why**: the type 16 structure in the AMI table at 1871 declares 35 bytes while the real next header is at 1896, inside the claimed formatted area. Scanning forward from 1906 skips the type 19 at 1896; the true defect is a too-long previous length, not a garbage header.

**Risk**: a firmware whose malformed structure did have strings is not repaired, and the whole table still fails. The captured table is the fixture, so a change in the heuristic shows up as a test failure rather than a silent table change.
