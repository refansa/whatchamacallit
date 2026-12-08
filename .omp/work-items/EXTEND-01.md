# EXTEND-01: Complete the codename table beyond the parity seed

**Section:** Post-parity extensions · **Milestone:** after parity · **Status:** open
**Depends on:** ABT-03, BEN-01, BEN-02, BEN-03, BEN-04, CAC-01, CAC-02, CAC-03, CAC-04, CPU-05, CPU-11, CPU-12, CPU-13, CPU-14, CPU-15, CPU-16, CPU-17, CPU-18, CPU-19, CPU-20, GPU-01, GPU-02, GPU-03, GPU-04, GPU-05, GPU-06, GPU-07, GPU-08, GPU-09, GPU-10, GPU-11, GPU-12, GPU-13, GPU-14, MB-08, MB-09, PLT-09, PLT-10, PLT-11, PLT-12 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

`CPU-02` seeds the codename CSV with the current and previous two generations and explicitly says to grow it later, but no scheduled item owns that growth. The shipped table has 33 rows over 19 distinct `(vendor, family, model)` keys, while libcpuid's Intel and AMD recognition tables hold roughly 888 rows. Parts outside the seed render `Code Name unknown`, an empty `Technology`, and lose the codename-based package fallback. Meteor Lake, Arrow Lake, Lunar Lake, Turin, Strix Point, Krackan Point, and Strix Halo are the obvious holes today.

This item is deliberately last. It exists so the gap is written down rather than remembered, and it must not be started while any item above remains open.

## How to do it

1. Extract every libcpuid row that has a display family and display model into the CSV shape `vendor,family,model,pattern,name,technology`, preserving the vendor, family, and model key that `CPU-02` established.
2. Keep the brand pattern as a substring that disambiguates shared keys; do not add a second lookup table to this file.
3. Add a coverage command or test that reports how many CSV keys exist per vendor and family, plus the missing modern codenames, so growth is measurable instead of a one-time edit.
4. Regenerate with `go generate ./pkg/cpuid` and keep the generator the only writer of `codename_gen.go` and `codename_gen` literals split across lines.
5. When the table changes, re-check the socket table for rows whose codename no longer matches, and add the missing socket rows for the new codenames.

## Verification

- `go generate ./pkg/cpuid` is byte-idempotent: run it twice and compare the two generated files.
- Every new row has a non-empty name and technology, no duplicate `(vendor, family, model, pattern)`, and the generated slice stays sorted.
- A coverage report says how many libcpuid keys are represented and lists the modern codenames still absent; the count only moves upward between runs.
- Fixtures for each newly added generation resolve both `Code Name` and `Technology`, and a deliberately absent part still returns `unknown`.
- `go build ./...`, `go vet ./...`, `go test ./... -count=1`, both cross-builds, `gofmt`, `golangci-lint`, `task addlicense-check`, and the literal checker stay green.
