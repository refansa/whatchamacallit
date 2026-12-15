# PCI name table differences

## ENHANCE-10: the table ships as an embedded data file

**Item**: ENHANCE-10, ship the pci.ids table inside the binary.

**Asked**: ship `pci.ids` directly, the way `socket.csv` and `codename.csv` are shipped, which means compiling it into Go source with `pkg/cpuid/gen`.

**Shipped**: `pkg/pci/data/pci.ids` is embedded with `//go:embed` and parsed by the existing `pkg/pci` parser on first use.

**Why**: the 2026.12.12 snapshot holds 43,939 entries, so generated Go literals would add a multi-megabyte source file and a slower compile, while `go:embed` adds the same bytes to the binary once and reuses a parser that already handles the format.

**Risk**: the table freezes at build time while upstream regenerates daily, so a card newer than the snapshot shows hex until the next release. The BSD-3-Clause option is taken under the dual license, which keeps the MIT repository free of GPL obligations.

## ENHANCE-11: no cleanup step, and the cache outlives the build

**Item**: ENHANCE-11, fetch a newer pci.ids on demand.

**Asked**: remove the cached table when only the metadata file would remain, and treat the cached fetch as a refresh of the embedded baseline.

**Shipped**: the table and its metadata are only ever written after a complete download that parses to at least one vendor, so no state exists where metadata sits alone. The cache is consulted on every start and is not keyed to a binary version.

**Why**: writing the table only after validation removes the partial state the cleanup step was meant for. Keying the cache to the build would throw away a newer table on every upgrade.

**Risk**: a cached table keeps answering after a downgrade, so an older binary prints newer names than its embedded copy. Deleting the cache directory restores the embedded snapshot.

## ENHANCE-10: the system copy of pci.ids is no longer consulted

**Item**: ENHANCE-10, ship the pci.ids table inside the binary.

**Asked**: ship a table so Windows resolves names.

**Shipped**: `systemNamePaths` is gone, so `/usr/share/hwdata/pci.ids` and `/usr/share/misc/pci.ids` are never read. Precedence is the user cache, then the embedded snapshot.

**Why**: one table on every platform keeps names identical across systems, and a distro package that already tracked upstream daily was the reason the old lookup existed.

**Risk**: a Linux machine whose `hwdata` is newer than the build date now prints older names until `--update-pci-ids` runs. The banner names the active table, so the date is visible.
