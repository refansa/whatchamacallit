# CPU-09: Stepping label

**Section:** CPU tab · **Milestone:** M2 · **Status:** open
**Depends on:** CPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The stepping is the low four bits of leaf 1 EAX, and it is the only CPUID field printed without a hex prefix in CPU-X: `std::to_string(cpu_id->x86.stepping)`. This item reads it and matches that formatting quirk, because a reviewer comparing dumps will notice.

## How to do it

1. Add `Stepping(eax uint32) uint32` returning `eax & 0xF`.
2. Format decimal, no prefix. Add a comment-free test asserting `5`, not `0x5`, since this is the one field that differs.
3. On Windows, prefer CPUID; the registry `Update Revision` value is a different number on some parts.
4. Optionally add the CPU-Z-style revision name later; that is CPU-Z delta work, not parity, and must not change this row.

## Verification

- Fixture asserting decimal formatting for a stepping of 10 and 15, the multi-digit cases.
- Exact equality against `cpu-x --dump` stepping on the same host.
- A test asserting the decimal flag does not change this row, because CPU-X does not consult it here.
