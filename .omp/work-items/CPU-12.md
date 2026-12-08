# CPU-12: Instruction set string

**Section:** CPU tab · **Milestone:** M2 · **Status:** open
**Depends on:** CPU-07, CPU-15 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The instructions row is a comma-separated list of feature names, prefixed `HT` on Intel and `SMT` on AMD when threads exceed cores, and it is the longest single line in the CPU tab. CPU-X orders the flags by category (SIMD, crypto, virtualization, x86-64) and brackets grouped families, so the string reads `MMX (+), SSE, SSE2, SSSE3, …`.

## How to do it

1. Add `pkg/cpuid/features.go` with an ordered slice of `{ leaf, reg, bit, name, group }` matching CPU-X’s order: MMX, 3DNow, the SSE family, AVX, AVX2, AVX512, FMA, then AES, CLMUL, RDRAND, SHA, SGX, then VT-x and AMD-V, then x86-64.
2. Read leaf 1 ECX and EDX, leaf 7 subleaf 0 EBX, `0x80000001` ECX and EDX, and `0x80000007`. Use one reader so a fixture drives the whole string.
3. Implement the grouping brackets: a feature whose name starts and ends with punctuation is joined to the previous token without a comma, which is how CPU-X produces `SSE(1, 2, 3, 3S, 4.1, 4.2)` style output.
4. Prefix `HT` or `SMT` only when `Cores < Threads`, and only once, before the first real feature.
5. On Windows the CPUID reads are identical; `x/sys/cpu` can supply a cross-check for the common flags.

## Verification

- Feature fixture for one Intel part and one AMD part, asserting the full string character for character against a captured `cpu-x --dump`.
- A fixture where every tested bit is zero asserts an empty string, not a trailing comma.
- SMT fixture where threads equal cores asserts no prefix; another where threads double asserts exactly one.
- The string is stable across two reads with the same fixture, proving no map iteration order leaks in.
