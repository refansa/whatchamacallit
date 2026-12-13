# PLT-12: Fixture harness

**Section:** Platform foundations · **Milestone:** M10 · **Status:** done
**Depends on:** PLT-03, CPU-01, MB-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Parity has to be measured, not remembered. CPU-X pins its awk and grep expressions against captured driver output and fails when a run leaves a field empty. This item builds the Go equivalent of the fixtures and the golden helper: a layout, one parser test per source, a rewrite flag that behaves the same everywhere, and an orphan check so dead captures do not accumulate. The workflow that consumes them is [CI-06](CI-06.md).

## How to do it

1. Fix the layout: `testdata/` inside each package for its own fixtures, `internal/testdata/` for cross-package captures such as a CPUID dump and a DMI table. Binary fixtures go in `*.bin`; text in `*.txt` with LF endings.
2. Add `internal/testutil/golden.go` with `AssertGolden(t, got []byte, path string)` supporting `-update` to rewrite. Every golden test uses it, so the update flag behaves the same everywhere.
3. Write the source-name rule into a short README in `testdata`: every parser has a test that reads a fixture, and every parse path with a fallback has a fixture for the fallback firing.
4. Commit the expected-known table the parity job reads: field name, tab, and whether the field is expected on every host or only on hardware that has the source. Keep it next to the cross-package fixtures, and add the test that fails when a table row names a field that no collector emits.
5. Whole-model goldens must inject a stub `Bench` into `collect.Caches`. The shipped collector re-measures every two seconds and `report` waits for a result, so a real benchmark makes a golden run non-deterministic; the `Bench` field is the seam every collector already exposes.

## Verification

- Locally: `go test ./... -count=1` passes with no network and no hardware beyond what the fixtures provide.
- `go test ./internal/format -update` rewrites goldens, and a second run without `-update` passes; a hand edit to a golden makes the run fail with a diff.
- Every fixture file is referenced by at least one test; add a test that walks `testdata` and fails on an orphan, so dead captures do not accumulate.
- Every row in the expected-known table names a label that a collector emits.

## Implementation notes

`internal/testutil` now owns `AssertGolden` with the shared `-update` flag and a line diff; the render tree, JSON, and HTML goldens use it, and their private helpers are gone.

`internal/testdata/expected-known.txt` is the table the parity job reads, one `Tab|Frame|Label|scope` per line. `TestExpectedKnownNamesFields` builds the System, CPU, and About tabs and fails when a row names a field no collector emits or when an `always` row is not known. `TestFixturesAreReferenced` walks every `testdata` directory and fails on an unreferenced capture, reading the package sources plus any manifest for the names.

The fixture rules live in `internal/testdata/README.md`. The workflow half is CI-06.
