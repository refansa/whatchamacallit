# ENHANCE-11: Fetch a newer pci.ids on demand

**Section:** PCI name resolution · **Milestone:** independent of parity · **Status:** done
**Depends on:** ENHANCE-10 · **Index:** [work items](README.md)

## What this is

ENHANCE-10 puts a dated pci.ids into the binary, so every install resolves the cards that existed on the build date. A card released after that date prints hex. This item adds a way to pull a newer table and keep it, without the program ever reaching the network on its own.

Nothing fetches during collection, refresh, `report`, or TUI startup. The fetch runs only when the user passes `--update-pci-ids`, mirroring how `--issue` writes a file and exits.

## Facts the design rests on

- pciutils itself installs a snapshot and ships `update-pciids` as a command, which is the shape this item copies ([update-pciids.sh](https://raw.githubusercontent.com/pciutils/pciutils/master/update-pciids.sh)).
- The canonical endpoint is `https://pci-ids.ucw.cz/v2.2/pci.ids`. It answers with `ETag`, `Last-Modified`, and `Accept-Ranges`, and serves gzip when asked, 379,524 bytes on the wire against 1,699,881 raw. The project asks clients to cache responsively and to use compression ([pci-ids.ucw.cz](https://pci-ids.ucw.cz/)).
- The GitHub mirror is `https://raw.githubusercontent.com/pciutils/pciids/master/pci.ids`. It returns `Cache-Control: max-age=300` and a weak `ETag`, with no `Last-Modified`, so it is the fallback only.
- Snapshots are cut daily at 02:15 UTC, and the `Version:` and `Date:` lines inside the file carry the identity.

## How to do it

1. Add `pkg/pci/fetch.go` with `Fetch(ctx, client, cacheDir) (Result, error)`. `Result` carries the table version, the fetch time, and whether the response was `304`.
2. Cache in `os.UserCacheDir()/whatchamacallit/`, using `pci.ids` for the table and `pci.ids.meta.json` for `etag`, `last_modified`, `version`, and `fetched_at`. The config directory stays for `config.json`; the cache directory holds data the program can regenerate.
3. Send `If-None-Match` and `If-Modified-Since` from the meta file. A `304` updates `fetched_at` and leaves the table alone. Accept-Encoding is handled by `net/http`, so the wire cost stays near 380 KB.
4. Cap the response with `io.LimitReader` at 16 MB, set a 30-second client timeout, and send `User-Agent: whatchamacallit/<version>`.
5. Write to a temporary file in the cache directory and rename it into place, so a dropped connection cannot leave a truncated table. Remove the table when only the meta file would remain.
6. Change `SystemNames` in `pkg/pci/names.go` to try the cache before the embedded table. A cached file that fails to parse is ignored in favour of the embedded one, and the failure is logged at warning level. The embedded table is never deleted or shadowed by a partial download.
7. Add the root flag in `cmd/root.go` beside `--issue`: `--update-pci-ids` runs the fetch, prints the cache path and the table version, and exits. A network or parse failure exits non-zero and leaves the previous table in place.
8. Extend the `pci.ids` diagnostics line from ENHANCE-10: `cached <version> (<date>)` or `embedded <version>`, resolved through the same precedence.
9. Add `docs/pci-names.md` covering the flag, the cache path, the precedence, the offline behaviour, and the note that the cached copy is data produced on the user’s machine, so the repository still redistributes nothing.

The flag rather than a config key keeps the network off unless a person asks for it. A config key would let a shared config turn the program into a network client on every host that reads it.

## Verification

- `TestFetchWritesCache` serves the fixture table from `httptest` and asserts the table, the meta file, and the reported version.
- `TestFetchHonoursValidators` returns `304` and asserts the table is untouched while `fetched_at` moves.
- `TestFetchRejectsOversizedBody` streams past the cap and asserts a clean error with no file written.
- `TestFetchKeepsPreviousTableOnError` serves `500` against a populated cache and asserts the old file survives byte for byte.
- `TestSystemNamesPrefersCache` writes a two-vendor table into a temporary cache directory and asserts the lookup answers from it, while `TestSystemNamesFallsBackToEmbedded` corrupts that file and asserts the embedded table still answers.
- The collector tests keep their injected `Names` field, so no test reaches the network. `httptest` is the only server.
- `go test ./pkg/pci ./internal/diagnostics ./cmd -count=1`, `go test ./...`, `go build ./...`, `GOOS=linux GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.
- The flag is exercised by hand against the live endpoint once, and the Result records the downloaded size and the printed version.

## Risk

The cache lives outside the build, so two machines running the same binary can print different names, which no golden can pin. The precedence rule makes that visible in the diagnostics line, and `--issue` carries it. A cached table also outlives a binary upgrade, so a downgrade to an older build keeps using the newer table; clearing the directory restores the embedded one. The fetch is the only network call in the program, and the flag is the only way to reach it.

## Result

`pkg/pci/fetch.go` holds `Fetch`, `CacheDir`, `DefaultClient`, and the metadata type. The flag is `--update-pci-ids` in `cmd/root.go`, and it prints the cache path and the version. `pkg/pci/active.go` resolves the cache before the embedded table, and the diagnostics probe reports `embedded <version>` or `cached <version> (<date>)` through `Info.Summary`.

The live run printed `C:\Users\thumbleweed\AppData\Local\whatchamacallit\pci.ids` and `2026.12.12`, and the following `--version` reported `pci.ids cached 2026.12.12 (2026-12-13)`.

`TestFetchWritesCache`, `TestFetchHonoursValidators`, `TestFetchRejectsOversizedBody`, `TestFetchKeepsPreviousTableOnError`, `TestSystemNamesPrefersCache`, and `TestSystemNamesFallsBackToEmbedded` pass. The embedded tests isolate themselves from the user cache, so a machine that has run the flag still tests the embedded table.
