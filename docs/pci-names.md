# PCI name table

whatchamacallit prints vendor and device names instead of raw IDs, and it carries a copy of the PCI ID database so this works on every system, including Windows, which ships no such file.

## Where the names come from

Two tables exist, and the program prefers the newer one:

1. `pci.ids` in the user cache directory, written by `--update-pci-ids`.
2. `pci.ids` compiled into the binary at build time.

The cache path is `<user cache>/whatchamacallit/pci.ids`. On Linux that is usually `~/.cache/whatchamacallit/pci.ids`, on Windows `%LocalAppData%\whatchamacallit\pci.ids`. A cached file that cannot be parsed, or that parses to nothing, is ignored with a warning and the embedded table answers instead.

Nothing reads `/usr/share/hwdata/pci.ids` or any other system copy, so the printed names no longer depend on whether the machine has `hwdata` installed.

## Updating the table

```bash
whatchamacallit --update-pci-ids
```

The command downloads `https://pci-ids.ucw.cz/v2.2/pci.ids`, validates it, writes it to the cache, and prints the path and the table version. Nothing is fetched during collection, refresh, `report`, or TUI startup.

The fetch sends `If-None-Match` and `If-Modified-Since` from the stored metadata, so an unchanged table comes back as `304` and costs one request. Responses are capped at 16 MB with a 30-second timeout, and the file is written through a temporary file and a rename, so an interrupted download leaves the previous table intact.

To go back to the embedded table, delete the cache directory.

## Which table is in use

`--version` and `--issue` print one line for it:

```text
pci.ids embedded 2026.12.12
pci.ids cached 2026.12.12 (2026-12-13)
```

The embedded version is the snapshot taken when the binary was built. The cached date is when the last successful fetch ran, which may be older than the data if the server answered `304`.

## Licensing

The database is compiled from public facts and published under `GPL-2.0-or-later OR BSD-3-Clause`. The embedded copy uses the BSD option, and its terms are in `pkg/pci/data/LICENSE`; see [credits](credits.md). A cached table is data your machine downloaded, not something this repository redistributes.
