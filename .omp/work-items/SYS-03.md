# SYS-03: Uptime

**Section:** System tab · **Milestone:** M1 · **Status:** open
**Depends on:** PLT-03 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Days, hours, minutes, and seconds since boot. CPU-X formats it as `%i days, %i hours, %i minutes, %i seconds` from `gmtime` of the uptime seconds, which is a short formatter once the seconds are read.

## How to do it

1. On Linux, parse `/proc/uptime` and take the first field as seconds, ignoring the idle field.
2. On Windows, call `GetTickCount64` and divide by 1000.
3. Split into days, hours, minutes, seconds with integer division, then format exactly as CPU-X does, including the plural nouns and the comma separators.
4. Keep sub-second precision out of the string. A reader comparing two runs does not need milliseconds and rounding noise makes diffs noisy.

## Verification

- A `/proc/uptime` fixture asserting a known split, including a value over one day and one under one minute.
- A live test asserting the value is within 2 seconds of the arithmetic from `/proc/uptime` read in the test.
- The dump string matches CPU-X’s format character for character on the same host.
