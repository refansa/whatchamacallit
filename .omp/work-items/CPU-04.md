# CPU-04: Technology (process node) label

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** CPU-02 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

`12 nm` beside the codename tells the reader how old the silicon is. CPUID does not report it directly on most parts, so this is a table lookup keyed by the same identity used for the codename, with an AMD-specific CPUID leaf as a partial cross-check.

## How to do it

1. Extend the codename CSV from CPU-02 with a `technology_nm` column, so one row feeds both labels and the two can never disagree.
2. On AMD, read CPUID `0x8000001E` where available for the node identifier, but treat the table as authoritative because the leaf reports a family-level node, not the exact process.
3. Format as `%d nm`, with a single space, matching CPU-X’s `technology_node` string. On Windows, use the same table; there is no per-part node value in WMI.
4. Handle the unknown case by leaving the row empty, not by printing `0 nm`.

## Verification

- `go test ./pkg/cpuid -run TestTechnology` asserts the string for three known parts and an empty result for an unknown one.
- Fixture test that changing the CSV column changes the output, proving the table is the single source.
- Cross-check against `cpu-x --dump` for each available part.
