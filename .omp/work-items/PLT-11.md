# PLT-11: Message catalogs

**Section:** Platform foundations · **Milestone:** M9 · **Status:** rejected
**Depends on:** PLT-08 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## Rejection

Declined by the maintainer on 2026-12-12. Do not implement this item, and do not schedule it again. A translation layer was built and reverted in full: the catalog package, the `locale` config key, and the renderer and TUI plumbing are gone.

## What this is

CPU-X ships 45 translations because every user-visible string passes through gettext. This item is marked out of parity scope in the work breakdown, but it belongs after the UI lands because the cost is low while the strings are still few. The item keeps every user-visible string behind one lookup so adding a language later does not require touching collectors.

## How to do it

1. Create `internal/i18n/i18n.go` with `T(key string) string` and `TF(key string, args ...any) string`, backed by an embedded map per locale using `go:embed`.
2. Define keys all the way up: tab names, section names, label names, value units, warning text, the TUI table, detail pane, and help panel entries, command help and error sentences, and the hidden-tab notice that a per-tab command prints. Collectors must receive a `*i18n.Catalog` rather than a global, so a test can load a fixed catalog.
3. Load the locale from configuration and `LANG`, defaulting to English. Missing key falls back to the key itself and logs once per key at debug level.
4. Ship one non-English catalog, picked to force right-to-left and plural handling through the code path rather than leaving it theoretical. Keep the parity claim honest: this is a structural item, not a translation effort.

## Verification

- `go test ./internal/i18n -run TestFallback` asserts a missing key returns itself and logs once.
- `go test ./internal/i18n -run TestCatalogCoverage` walks `model.Data` for a full machine and asserts every literal rendered string has a key, catching strings added outside the catalog.
- Switch the test locale and assert the dump changes only in text, with the same section count, row count, and states.
- A translated label containing wide characters is measured with a width table, not rune count, or the table column or detail pane drifts.
- `go vet ./...` and both OS builds stay clean.
