# Bench deviations

## BEN-01: two surfaces added after the item closed

**Item**: BEN-01, prime benchmark loops, score, and state.

**Asked**: the original text only promised that the state is observable through the model so a UI could show `Active` and `Inactive`.

**Shipped**: the work item gained step 8 (Enter starts and stops the run on the Bench tab) and step 9 (`--bench-mode`, the `bench_mode` key, and `m` cycling the mode), both at the user's request during the session that closed the item.

**Why**: without a consumer the controller was dead code, and `bench.Slow` was unreachable from any surface.

**Risk**: none identified; both are additive.

## BEN-01: default mode regression found and fixed

**Item**: BEN-01.

**Asked**: fast and slow loops, with a mode selection surface.

**Shipped**: a defect first. When the `bench_mode` key was added, the `Config.Default()` edit silently missed, so `BenchMode` kept its zero value, which is `Slow`, not `Fast`. `bench` without a flag ran slow mode until it was caught during the next batch.

**Why it slipped**: the zero value of the enum is a valid mode, so the compiler and the tests that set the mode explicitly had nothing to object to. The fix adds `BenchMode: bench.Fast` and `TestBenchModeDefaultsToFast`.

**Risk**: any binary built between the mode wiring and the fix reads the config default as slow.

## BEN-01: a benchmark is an explicit action

**Item**: BEN-01, and issue #13.

**Asked**: the benchmark surfaces should not tell three different stories.

**Shipped**: the decision that a benchmark is always explicit. `whatchamacallit bench` runs one full duration, the TUI starts and stops one with Enter on the Bench tab, and the report and `--dump` always show `Inactive`, now stated in both help texts.

**Why**: a snapshot that blocked for a minute would be unusable, and a benchmark result is not a property of the machine at capture time.

**Risk**: a dump alone can never carry a score; a reader must run the command or use the TUI.
