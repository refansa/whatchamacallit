# CAC-04: Cache test selector and names

**Section:** Caches tab · **Milestone:** M3 · **Status:** open
**Depends on:** CAC-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X lets the reader choose which of 30 bandwidth tests runs, and marks tests the CPU cannot execute as `(unavailable)`. The selector is a CLI flag, a settings key, and a row in the Test frame. This item adds the name table, the index bounds, and the instruction-availability marking.

## How to do it

1. Add `pkg/cache/tests.go` with the 30 test names copied from `src/core/bandwidth/libbandwidth.h` in the same order, because the CLI index refers to position.
2. Tag each test with its instruction requirement: none, SSE2, AVX2, or AVX512. At startup check the requirement against `x/sys/cpu` flags and mark the test unavailable rather than running it and faulting.
3. Add `--cachetest N` with CPU-X’s bounds behaviour: an out-of-range value resets to zero and warns, it does not fail.
4. Format the selected name as `#%2i: %s` with ` (unavailable)` appended, matching CPU-X’s `asprintf` format.
5. Persist the choice through the configuration key from PLT-09 so it survives a restart.

## Verification

- A table test over the 30 names asserts order and spelling against the captured list.
- An availability test with a fake feature set asserts AVX512 is marked unavailable on an SSE2-only CPU, and that no test is both available and unavailable.
- A bounds test at -1, 0, 29, and 30 asserts the reset-and-warn behaviour.
- The selected name renders in the Test frame and matches what `--cachetest N` selects, compared through the model.
