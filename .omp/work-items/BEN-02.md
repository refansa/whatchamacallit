# BEN-02: Threads parameter

**Section:** Bench tab · **Milestone:** M8 · **Status:** done
**Depends on:** BEN-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

How many workers the benchmark runs. CPU-X bounds it at the logical CPU count and resets an invalid value to one with a warning. This item adds the parameter, the bound, and the formatting of the row.

## How to do it

1. Add `Parameters.Threads` with a setter that validates `1 <= n <= runtime.NumCPU()` and resets out-of-range values to one.
2. Expose it as a `--bench-threads` flag and a `bench_threads` settings key, threaded through `collect.NewBenchWithConfig` so the TUI and report honor it the way they already honor `bench_mode`.
3. Format as a bare decimal string, which is what CPU-X’s `set_threads` writes.
4. Record the reason for a reset in the log rather than failing the command.
5. If a TUI binding is added, pick one that does not collide with Enter, `m`, or `t`, which are already taken.

## Verification

- Bounds test at 0, 1, NumCPU, and NumCPU plus one asserts the reset behaviour.
- A run with two threads produces roughly twice the count of a one-thread run on an idle machine, asserted with a loose tolerance so the test does not flake.
- The flag and the settings key agree when both are set, with the flag winning.
