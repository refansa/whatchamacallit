# PLT-12: Fixture harness and CI gate

**Section:** Platform foundations · **Milestone:** M10 · **Status:** open
**Depends on:** PLT-03, CPU-01, MB-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Parity has to be measured, not remembered. CPU-X pins its awk and grep expressions against captured driver output and fails CI when a run leaves a field empty. This item builds the Go equivalent: a fixture layout, a golden helper, a per-parser test rule, and a CI job with a Linux and a Windows target that fails on a regression.

## How to do it

1. Fix the layout: `testdata/` inside each package for its own fixtures, `internal/testdata/` for cross-package captures such as a CPUID dump and a DMI table. Binary fixtures go in `*.bin`; text in `*.txt` with LF endings.
2. Add `internal/testutil/golden.go` with `AssertGolden(t, got []byte, path string)` supporting `-update` to rewrite. Every golden test uses it, so the update flag behaves the same everywhere.
3. Write the source-name rule into a short README in `testdata`: every parser has a test that reads a fixture, and every parse path with a fallback has a fixture for the fallback firing.
4. Add `.github/workflows/ci.yml` with three jobs: build on `linux/amd64` and `windows/amd64`; `go test ./...`; and a `parity` job that runs the binary and fails if any field marked expected-known is empty. The expected-known set comes from a small table committed in the repo.
5. Keep the parity job hardware-dependent, so it runs on the maintainer’s runners rather than every push, and make the build and unit-test jobs required checks.
6. Whole-model goldens and the parity job must inject a stub `Bench` into `collect.Caches`. The shipped collector re-measures every two seconds and `report` waits for a result, so a real benchmark makes a golden or parity run non-deterministic; the `Bench` field is the seam every collector already exposes.

## Verification

- Deliberately stub one collector, push, and confirm the parity job fails while the unit tests still pass. That is the property the gate exists for.
- Locally: `go test ./... -count=1` passes with no network and no hardware beyond what the fixtures provide.
- `go test ./internal/format -update` rewrites goldens, and a second run without `-update` passes; a hand edit to a golden makes the run fail with a diff.
- Every fixture file is referenced by at least one test; add a test that walks `testdata` and fails on an orphan, so dead captures do not accumulate.
