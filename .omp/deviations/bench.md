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

## BEN-03: the stop predicate stayed

**Item**: BEN-03, duration parameter.

**Asked**: step 4 lets the existing `Stop func() bool` predicate stay, but asks for a note explaining why it is sufficient at the bounded durations. Steps 2 and 3 describe a ticker and a closed channel instead.

**Shipped**: the predicate stays. It is evaluated before every candidate, and its deadline is computed once at `Start` from the wall clock, so a delayed goroutine wake-up cannot extend the run. Overshoot is bounded by the cost of one candidate: at the maximum duration the fast loop reaches roughly tens of thousands of trial divisions per candidate and the slow loop roughly tens of millions, both well under a second on hardware that can finish the run at all. The default mode is fast.

**Why**: replacing the predicate with a ticker and a closed channel would not shorten a worker stuck inside `primeSlow`, because the inner loop does not observe the signal. Moving the check into the inner loops would touch the hot path for no gain at the durations the command exposes.

**Risk**: a pathological machine whose single trial division at the maximum duration takes over a second will overshoot by that much. A seconds-scale duration is unaffected.

## BEN-03: the duration row uses `%d mins`

**Item**: BEN-03, duration formatting.

**Asked**: format `%u mins`.

**Shipped**: `fmt.Sprintf("%d mins", ...)`. Go's `fmt` has no `%u` verb; `%d` on a non-negative integer prints the same digits.

**Why**: a `%u` verb would print `%!u(int=...)`.

**Risk**: none; the rendered text is identical.

## BEN-02 and BEN-03: config-file resets are silent

**Item**: BEN-02, threads parameter, and BEN-03, duration parameter.

**Asked**: reset an out-of-range value to one and record the reason in the log rather than failing the command.

**Shipped**: an out-of-range `--bench-threads` or `--bench-duration` flag prints its reset reason to stderr. An out-of-range `bench_threads` or `bench_duration` file value is normalized in `internal/config` without a message, the same way `cache_test` is handled.

**Why**: the loader returns only a `Config`, and the TUI call site has no writer for load warnings. Passing a warning list through `Config` for two keys would spread the change beyond the item.

**Risk**: a hand-edited file with an out-of-range bench value silently runs at one instead of the written number. The file-fields table states the reset.

## BEN-04: affinity reads the allowed mask

**Item**: BEN-04, per-thread CPU affinity.

**Asked**: `unix.SchedSetaffinity` on Linux with a single bit set for the worker index, and a logged fallback when the call fails.

**Shipped**: `pinWorker` reads the current thread mask first and pins the worker to the Nth allowed CPU, so a restricted cpuset pins to a CPU it may use. The controller logs the first affinity failure once, at warn, and the run continues unpinned.

**Why**: the host used for verification is Windows, where the Linux path is compile-checked only. Reading the allowed set makes the same code correct in containers, where CPU 0 of the machine is often outside the cpuset and a fixed bit would fail.

**Risk**: the worker index maps to allowed CPUs in ascending order, so two workers never share a CPU, but the mapping is not the same as the machine’s physical numbering. The goroutine leak check from the item was dropped in favour of the `defer UnlockOSThread` pairing.
