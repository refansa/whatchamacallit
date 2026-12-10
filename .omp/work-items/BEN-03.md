# BEN-03: Duration parameter

**Section:** Bench tab · **Milestone:** M8 · **Status:** open
**Depends on:** BEN-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

How long the benchmark runs, in minutes. CPU-X bounds it below 1440 minutes and resets invalid values to one. The stop timing is the interesting part, because a benchmark that overruns its stated duration is a bug a reader will notice.

## How to do it

1. Add `Parameters.Duration` with a setter validating `1 <= n < 1440`, resetting to one otherwise, exposed as `--bench-duration` and a `bench_duration` key through `collect.NewBenchWithConfig`.
2. Drive the stop from a ticker rather than a single timer, so the elapsed time is computed from the wall clock and survives a delayed goroutine wake-up.
3. Signal workers through a closed channel rather than a shared boolean polled per iteration, so a worker blocked in a long trial division still sees the stop promptly.
4. The shipped controller stops through a `Stop func() bool` predicate checked per candidate. Either replace that predicate with the closed channel this item describes, or say in the implementation note why the predicate is sufficient at the bounded durations.
5. Format `%u mins`, matching CPU-X.

## Verification

- A one-minute run stops within 60 seconds plus or minus one second, measured in the test.
- A zero or 1440-minute value resets to one and logs the reason.
- A stop request from another goroutine ends the run early and the reported elapsed time is accurate to within the ticker interval.
