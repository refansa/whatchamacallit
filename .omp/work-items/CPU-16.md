# CPU-16: CPU usage percentage

**Section:** CPU tab · **Milestone:** M3 · **Status:** done
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

A live number in the Clocks frame. CPU-X keeps the previous `/proc/stat` sample in a package static and computes the busy delta over the total delta. This item reproduces that, including the first-call behaviour where the previous sample is the zero struct and the result is meaningless.

## How to do it

1. Add `pkg/cpuusage/usage.go` with a `Sampler` holding the previous counters and a `Sample() (float64, error)`.
2. Parse `/proc/stat` line one fields: user, nice, system, idle, iowait, irq, softirq. CPU-X sums user, nice, system, and intr against the same plus idle; use irq and softirq in place of `intr`, which is the Linux equivalent.
3. Return 0 on the first sample and store it, so the second call has a baseline. A first-call value of 100 percent is the common bug here.
4. On Windows, use two `GetSystemTimes` calls with the same pattern, summing kernel and user against idle.
5. Format `%6.2f %%` through the shared formatter.

## Verification

- Two captured `/proc/stat` snapshots one second apart with a known load assert a value within 1 percent of the arithmetic answer.
- First-call test asserts 0 and no error, and that the second call is non-zero given a delta fixture.
- A gap test where the two snapshots are identical asserts 0, not a division by zero.
- Live check against `top -bn1` within a few percent.

## Status note

Closed by PLT-09: the TUI refresh ticker reruns the CPU collector while the CPU tab is visible, and the live TUI showed a non-zero `Usage` value.
