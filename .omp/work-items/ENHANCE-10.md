# ENHANCE-10: Ship the pci.ids table inside the binary

**Section:** PCI name resolution · **Milestone:** independent of parity · **Status:** done
**Depends on:** MB-09, GPU-02 · **Index:** [work items](README.md)

## What this is

`pkg/pci/names.go` builds the PCI name table from a file on the machine, checking `/usr/share/hwdata/pci.ids` and then `/usr/share/misc/pci.ids`. Windows ships neither, so `SystemNames` returns `ErrNamesUnavailable` there and the chipset and graphics rows print raw IDs. Minimal Linux images have the same problem. `.omp/deviations/graphics.md` records this under GPU-02 and names an embedded table as one of the two ways out.

The item ships the file with the binary and drops the on-disk search, so every build carries a table that matches the hardware it describes.

## Facts the design rests on

- The 2026.12.12 snapshot is 1,699,881 bytes over 43,939 lines, and the project regenerates it daily ([pci-ids.ucw.cz](https://pci-ids.ucw.cz/), [raw file](https://raw.githubusercontent.com/pciutils/pciids/master/pci.ids)).
- The data is dual-licensed `GPL-2.0-or-later OR BSD-3-Clause`, held by Martin Mares and Albert Pool ([home page](https://pci-ids.ucw.cz/), [mirror README](https://github.com/pciutils/pciids)). This item takes BSD-3-Clause, so the notice and disclaimer travel with the binary.
- The header carries `Version` and `Date`, which gives a snapshot identifier to pin and test.
- The parser in `pkg/pci/names.go` already handles the full file, skipping subsystem and class sections. Nothing about the format is missing.

## How to do it

1. Vendor `pkg/pci/data/pci.ids` at one snapshot from `https://pci-ids.ucw.cz/v2.2/pci.ids`, keeping the header verbatim so `Version` and `Date` stay in the file.
2. Add `pkg/pci/data/LICENSE` with the BSD-3-Clause text and both holders. The repository `LICENSE` stays MIT, and `docs/credits.md` records the third-party terms and the snapshot date. `addlicense` leaves `.ids` alone, so no license header goes in the data file.
3. Embed the file with `//go:embed data/pci.ids`. `SystemNames` parses it once through the existing `sync.Once` and the existing parser. Keep `LoadNames` for the subset fixture.
4. Delete `systemNamePaths`. `ErrNamesUnavailable` now only covers a parse failure of the embedded file, so reword it.
5. Pin `pciIDsVersion` next to the embed. A test reads the embedded header’s `Version` line and fails when the constant and the file disagree.
6. Change the diagnostics probe. `pci.ids` is never absent now, so `Probes` reports a `pci.ids embedded: <version>` line instead of found or absent, and `Banner` prints it in the same position. Update `TestBannerKeepsProbeOrder`, which asserts the current ordering and text.
7. Update the example row in `docs/detail-descriptions.md` that says the name comes from the system list on Linux, and close GPU-02 in `.omp/deviations/graphics.md` with the new source.
8. Record in `.omp/deviations/pci.md` why the table is embedded as a data file rather than compiled into Go source like `socket.csv` and `codename.csv`.

The CSV route was rejected on scale, not taste. `pkg/cpuid/gen` turns a few hundred rows into Go literals; 43,939 entries would produce a multi-megabyte generated file and a slower compile, while `go:embed` adds the bytes once and reuses the parser that exists.

## Verification

- `TestEmbeddedNamesResolve` looks up a vendor and a device known to the pinned snapshot, such as `0x8086` Intel and `0x1002` AMD, and fails if both miss.
- `TestEmbeddedVersionMatchesConstant` compares `pciIDsVersion` with the header line in the embedded file.
- `TestEmbeddedTableHasNoClassEntries` proves the class section still does not leak into vendors or devices on the full file.
- `TestNamesParseCost` benchmarks the first parse and fails above 50 ms, so a slow table cannot land on the Graphics tab fill.
- `TestBannerKeepsProbeOrder` passes with the embedded line, and `--issue` prints it.
- `go test ./pkg/pci ./internal/diagnostics ./internal/collect -count=1`, `go test ./...`, `go build ./...`, `GOOS=linux GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.
- Binary size is measured before and after and reported in the Result.

## Risk

The table freezes at build time while the upstream file changes daily, so a card released after the snapshot prints hex until the next release. The binary grows by the file size, about 1.7 MB on a 12.5 MB binary, and the first Graphics or Motherboard fill pays for one parse of 43,939 lines. Taking the BSD option keeps the MIT repository free of GPL obligations; the other option would make the whole binary GPL.

## Result

`pkg/pci/data/pci.ids` is the 2026.12.12 snapshot: 1,699,881 bytes, 43,939 lines, 2,526 vendors. `//go:embed` in `pkg/pci/embedded.go` carries it, `parseNames` fills `version` and `date` from the header, and `resolve` answers from the embedded copy when no cache exists. The license text sits in `pkg/pci/data/LICENSE` with the holders, and `docs/credits.md` records the terms.

The binary grew by 1,699,840 bytes, measured with an empty data file in place: 18,214,400 to 19,914,240. Parse cost stays under the 50 ms cap in `TestEmbeddedParseCost`, the name the item called `TestNamesParseCost`. The banner now reads `pci.ids embedded 2026.12.12`.

`TestEmbeddedNamesResolve`, `TestEmbeddedVersionMatchesConstant`, `TestEmbeddedTableHasNoClassEntries`, and `TestEmbeddedParseCost` pass, as do the full suite, both builds, vet, lint, and the license check.
