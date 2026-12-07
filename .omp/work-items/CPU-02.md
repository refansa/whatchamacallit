# CPU-02: Code Name label and the curated CPU table

**Section:** CPU tab · **Milestone:** M2 · **Status:** open
**Depends on:** CPU-07, CPU-08 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

`Ryzen 7 2700X` needs `Pinnacle Ridge` beside it, and that string exists nowhere on the machine. It comes from a table keyed by vendor, family, and model, which is why CPU-X bundles libcpuid’s database. This is the largest data item in the plan: it is a table with thousands of rows and a maintenance story.

## How to do it

1. Add `pkg/cpuid/codename.go` with a sorted table `[]struct{ Vendor; Family, Model uint32; Name string }` and a binary search on `(vendor, family, model)`. Sorting at init keeps lookup O(log n) rather than the linear scan CPU-X does.
2. Seed the table from three sources: the Intel and AMD entries CPU-X inherits from libcpuid, the public Intel SDM model list, and a hand-checked set for the parts you actually have hardware for. Do not attempt full coverage in one pass; cover the current and previous two generations, then grow.
3. Add the longest-prefix match on the brand string as a secondary key, because some firmware reports a family and model shared by two codenames and only the brand string disambiguates.
4. On Windows, read `Win32_Processor.Name` through WMI as the brand string input to that secondary key. The registry `ProcessorNameString` is the cheaper read and should be used first.
5. Store the table in a generated file `pkg/cpuid/codename_gen.go` with a `go:generate` directive that reads a CSV in `pkg/cpuid/data/`. Hand-editing a 3000-line Go file is how this table rots.

## Verification

- `go test ./pkg/cpuid -run TestCodename` with fixtures for one Intel hybrid part, one AMD Zen part, one legacy AMD part, and one deliberately absent part that must return `unknown`.
- Generation test: run `go generate ./pkg/cpuid` and assert `git diff --exit-code`, so the committed file matches its CSV.
- Table validity test: every row has a non-empty name, no duplicate keys, and the slice stays sorted.
- On a machine with a known CPU, the dump’s Code Name matches what `cpu-x --dump` prints for the same part.
