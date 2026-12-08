# CPU-10: ARM identity quadruple

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** PLT-01, CPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

On ARM64 the CPU tab shows Implementer, Variant, Part Number, and Revision where the x86 tab shows family, model, and stepping. CPU-X swaps the rows by architecture and never shows both. This item makes the arch switch explicit and fills the ARM side from the main ID register.

## How to do it

1. Add `pkg/cpuid/arm.go` behind `//go:build arm64`, reading `MIDR_EL1` through `golang.org/x/sys/cpu` where it exposes it, else through a small assembly helper. Fall back to `/proc/cpuinfo` fields `CPU implementer`, `CPU variant`, `CPU part`, `CPU revision`.
2. Return a struct with all four values and a present flag. On x86, the same constructor returns not-present and the renderer omits the four ARM rows.
3. Format the first three as hex and the revision as decimal, matching CPU-X, which uses `format_cpuid_value` for the first three and `std::to_string` for the revision.
4. Map the implementer byte to a name only for the log; the UI shows the number, as CPU-X does.

## Verification

- ARM64 fixture from a captured `/proc/cpuinfo` asserting all four rows and their formatting.
- An x86 build test asserts the four rows are absent and the five x86 rows are present, by walking the model rather than comparing rendered text.
- Build test for `GOOS=linux GOARCH=arm64` and `GOOS=windows GOARCH=arm64`.
- Run on real ARM64 hardware and compare against `cpu-x --dump` there.
