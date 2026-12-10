# ISSUES-4: Cache test selection in every surface

**Section:** Issue follow-up · **Milestone:** M3 · **Status:** done
**Depends on:** - · **Index:** [issue #4](https://github.com/refansa/whatchamacallit/issues/4)

## What this is

`cache_test` and `--cachetest` work only in `whatchamacallit caches`. The TUI and report build the collector without config, and no key changes the test. Add a config-aware constructor, a TUI key that cycles available tests, and skip tests whose instruction sets are missing.

Implemented: `NewCachesWithConfig` makes `collect.All` honor `cache_test`, `Caches.CycleTest` advances to the next available test and resets the measurement, and `t` cycles it from the TUI through `model.TestCycler`, listed in the help panel.

## How to do it

1. Add `collect.NewCachesWithConfig` and use it in `collect.All`.
2. Add `Caches.CycleTest()` that advances to the next available test, resets the measurement, and reports whether it changed.
3. Add a `model.TestCycler` interface and bind `t` in all four keymaps, with the help panel entry.
4. Show the new selection in the Test frame.

## Verification

- A test asserts `All` honors `cache_test` and that cycling skips unavailable tests and resets the measurement.
- A TUI test over a `SimulationScreen` presses `t` on the Caches tab and asserts the Selected row changes.
- A TUI test presses `t` on the Caches tab and asserts the Selected row changes; a collector test asserts the configured index reaches the Test frame.
