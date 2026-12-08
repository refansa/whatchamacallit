# BEN-01: Prime benchmark loops, score and state

**Section:** Bench tab · **Milestone:** M8 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The Bench tab runs a prime-counting benchmark and shows a score and a state. CPU-X has two modes: a slow one that trial-divides up to the number, and a fast one that stops at the square root. Both share a counter across threads, and the score is the count reached in the time budget.

## How to do it

1. Add `pkg/bench/primes.go` with `run(cfg Config) uint64` implementing both loops. In slow mode a number is prime when the loop reaches the number itself; in fast mode it is prime when no divisor is found up to the square root.
2. Share the candidate counter with an atomic, and accumulate the prime count per worker then sum, which avoids a contended atomic on the hot path.
3. Add `pkg/bench/bench.go` with a controller exposing `Start`, `Stop`, `Status`, and the two score states, modelled on CPU-X’s `is_running` and `is_completed` flags.
4. Format the score with the remaining-time wording CPU-X uses: hours left, minutes left, or seconds left while running, and `in N hours` after it stops.
5. Keep the default duration at one minute, matching CPU-X, and make the state transition observable through the model so the UI can show `Active` and `Inactive`.

6. Add `cmd/bench/bench.go` with a `bench` Cobra command that runs the collectors backing the Bench tab and renders only that tab through the table renderer.

## Verification

- A fixed iteration count in fast mode returns the same prime count on repeated runs, which is the determinism property the test relies on.
- A one-second run with two threads reports a count greater than zero and a state that moves from `Inactive` to `Active` to `Inactive`.
- A stop before the duration elapses ends within 100 ms, which is the polling interval CPU-X uses.
- `go run . bench` renders only the Bench tab.
