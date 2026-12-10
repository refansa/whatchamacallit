# BEN-01: Prime benchmark loops, score and state

**Section:** Bench tab · **Milestone:** M8 · **Status:** done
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
7. Implemented: workers share one candidate counter, accumulate locally, and flush every 4096 candidates into the score the controller polls, so the tab shows a live count. The `bench` command runs one full duration and stops early on context cancellation.
8. Bind Enter to start and stop the run on the Bench tab. `internal/model.Runner` is the interface (`Start`, `Stop`, `Running`), `collect.Bench` satisfies it by delegating to its controller, and the TUI toggles the runner of the collector backing the current tab, so Enter elsewhere does nothing. The bench collector is mapped to the Bench tab so the refresh loop repaints the live score, and the help panel lists the key.
9. Select the mode from three surfaces. `--bench-mode` accepts `fast` or `slow` case-insensitively and overrides the `bench_mode` config key, the config key feeds `collect.NewBenchWithConfig` so the TUI and report honor it, and `m` on the Bench tab cycles the mode through `model.ModeCycler`. Cycling is refused while a run is active, because the running workers already captured their mode.

## Verification

- A fixed iteration count in fast mode returns the same prime count on repeated runs, which is the determinism property the test relies on.
- A one-second run with two threads reports a count greater than zero and a state that moves from `Inactive` to `Active` to `Inactive`.
- A stop before the duration elapses ends within 100 ms, which is the polling interval CPU-X uses.
- `go run . bench` renders only the Bench tab.
- Enter on the Bench tab starts the run, the next refresh renders `Active` with the score advancing, and Enter again returns it to `Inactive`. Enter on another tab leaves the run inactive.
- The toggle is exercised over a `SimulationScreen` and in a real pty, because a control key can arrive with a modifier a simulation does not reproduce.
- `bench_mode: "slow"` and `--bench-mode slow` both reach the controller's `Mode`, an unknown value fails the command before the run starts, and `m` is refused mid-run.
