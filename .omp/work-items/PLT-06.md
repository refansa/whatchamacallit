# PLT-06: Selection flags for type, core, stick, and card

**Section:** Platform foundations · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-04 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

CPU-X lets the reader pick which CPU core type, core, memory stick, or graphics card a tab shows, and it resets an out-of-range choice to zero with a warning rather than failing. This item adds those four flags on the root command, routes their values into `model.Selection`, and reproduces the clamp-and-warn behaviour.

## How to do it

1. Add four persistent int flags on the root command: `--type`, `--core`, `--stick`, `--gpu`, defaulting to 0. Persistent placement means every tab command sees them without duplicating wiring.
2. Add `model.ClampSelection(d *Data, s Selection) (Selection, []string)` that validates each index against the matching frame kind, returns zero for any index out of range, and returns one warning string per clamped flag.
3. Print each warning to stderr once, prefixed with the flag name, matching CPU-X’s wording shape: `Selected CPU core (%u) is not a valid number`. Do not abort.
4. Route the clamped selection through the renderers so `--dump` honours it too, not only the interactive modes. A dump of `--gpu 1` must show the second card’s values.
5. Document the interaction with `--core`: selecting a core also changes which core’s frequency and temperature are read, which is CPU-X’s behaviour and depends on the frequency item.

## Verification

- `go test ./cmd -run TestSelectionFlags` builds four frames of each kind, passes in-range and out-of-range values, and asserts the selected frame index and warning output.
- Run `go run . report --dump --stick 99` on a two-DIMM model and assert exit code 0 with a warning on stderr and the first stick rendered.
- A flag pointing at a tab that has no such frames (`--gpu` on a machine with no adapter) warns and renders nothing rather than panicking.
- Help output lists all four flags with a one-line description each.
