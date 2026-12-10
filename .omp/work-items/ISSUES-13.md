# ISSUES-13: Bench is an explicit action, documented per surface

**Section:** Issue follow-up · **Milestone:** M8 · **Status:** done
**Depends on:** - · **Index:** [issue #13](https://github.com/refansa/whatchamacallit/issues/13)

## What this is

`bench` runs a full run, the TUI toggles one with Enter, and the report shows `Inactive` because it never starts one. The decision here is that a benchmark is an explicit action, never part of a snapshot, and each surface says so where it matters.

Implemented as the decision to keep benchmarks explicit, stated in the `bench` and `report` help text and recorded in the Bench deviations file.

## How to do it

1. State in `cmd/bench` help that it runs one full duration and that the TUI starts one with Enter on the Bench tab.
2. State in `cmd/report` help that Bench stays `Inactive` in a snapshot.
3. Record the decision in the Bench deviation file rather than changing the collector.

## Verification

- `bench --help` and `report --help` carry the sentences.
- The report still renders `Inactive` with score 0.
- `bench --help` and `report --help` carry the sentences; the dump still shows Inactive.
