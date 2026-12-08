# CPU-07: Family and Display Family

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** CPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Two numbers, not one. The base family is CPUID leaf 1 EAX bits 8-11, and the display family is that value plus the extended family from leaf 1 EAX bits 20-27 when the base equals `0xF`. CPU-X prints both, in hex by default, and the arithmetic is where implementations go wrong.

## How to do it

1. Add `pkg/cpuid/family.go` with `BaseFamily(leaf1 uint32) uint32` and `DisplayFamily(base uint32, extended uint32) uint32` implementing the documented rule: if base is `0xF`, display is base plus extended, otherwise display equals base. Both extended fields come from the same leaf 1 EAX register, bits 20-27 and 16-19.
2. Read the leaves through the same reader used by the vendor item, so a fixture drives all of it.
3. Format through `format.CPUID(v, decimal)`, which prints `0x%X` by default and `%d` under the decimal flag.
4. On Windows, prefer CPUID for the same reason as the brand string: the registry `Identifier` string is a formatted composite and parsing it back into numbers is lossy.
5. Record in the frame the raw base and extended values for the issue log, even though only two rows show.

## Verification

- CPUID fixture with base `0xF` and a non-zero extended family asserts display equals base plus extended.
- CPUID fixture with base `0x6` asserts display equals base and the extended value is ignored.
- Decimal-flag test asserts both rows switch representation together.
- Cross-check on an AMD Zen host where base is `0xF`, the case that actually exercises the branch.
