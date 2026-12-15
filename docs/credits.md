# Credits

whatchamacallit ships third-party data. This page records it and the terms that travel with it.

## PCI ID database

- File: `pkg/pci/data/pci.ids`, snapshot 2026.12.12.
- Source: [pci-ids.ucw.cz](https://pci-ids.ucw.cz/), maintained by Martin Mares, Albert Pool, and volunteers of the PCI ID Project.
- License: `GPL-2.0-or-later OR BSD-3-Clause`. This project uses the BSD-3-Clause option, reproduced in `pkg/pci/data/LICENSE`.

The database is a compilation of factual data, and its copyright covers the aggregation and formatting. The table is regenerated upstream daily, so a snapshot ages. `--update-pci-ids` fetches a newer copy into the user cache; see [PCI name table](pci-names.md).

## Processor tables

`pkg/cpuid/data/codename.csv` and `pkg/cpuid/data/socket.csv` describe processor code names and sockets, and `pkg/cpuid/gen` compiles them into Go tables. Neither file records its origin or terms.

## Go modules

The remaining third-party code is Go modules declared in `go.mod`, under their own licenses.
