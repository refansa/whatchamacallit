# CPU-08: Model and Display Model

**Section:** CPU tab · **Milestone:** M2 · **Status:** done
**Depends on:** CPU-07 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The model arithmetic mirrors the family one: base model is leaf 1 EAX bits 4-7, extended model is the same register bits 16-19, and the display model is `(extended << 4) + base`. CPU-X prints both, hex by default. Getting the shift wrong produces a plausible-looking but wrong model, which then corrupts the codename lookup.

## How to do it

1. Add `pkg/cpuid/model.go` with `BaseModel(leaf1 uint32) uint32`, `ExtendedModel(leaf1 uint32) uint32`, and `DisplayModel(base, extended uint32) uint32` returning `(extended << 4) | base`.
2. Wire the display model into the codename lookup key, and add a test that the same fixture yields a codename only when the display model is used. That test is the real guard against a shift bug.
3. Format through the shared CPUID helper so the decimal flag applies.
4. On Windows, the same CPUID read; the registry `Identifier` string is only used for the vendor and family cross-check.

## Verification

- Fixture with extended model `0x3` and base `0x5` asserts display `0x35`.
- Fixture where extended is zero asserts display equals base, which catches an implementation that always shifts.
- Codename integration: the same fixture resolves a codename through the display model and fails to resolve through the base, proving the wiring.
- Cross-check rows against `cpu-x --dump` on a host whose extended model is non-zero.
- Note: the codename lookup in step 2 lands with `CPU-02`; until then the arithmetic is verified directly, and the integration test runs when the codename table exists.
