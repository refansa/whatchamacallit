# GPU-08: PCIe interface

**Section:** Graphics tab · **Milestone:** M7 · **Status:** done
**Depends on:** GPU-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

The link generation and width, as `PCIe Gen3x16 (current) / Gen4x16 (max)`. Readers use it to spot a card running at reduced width, which is a real performance problem. Windows cannot read configuration space, so this is one of the rows that closes as unavailable there.

## How to do it

1. On Linux, prefer `pp_dpm_pcie` on `amdgpu` and `nouveau`, parsing lines of the form `0: 2.5GT/s, x16 300Mhz *` where the trailing asterisk marks the active profile.
2. Fall back to `current_link_speed`, `current_link_width`, `max_link_speed`, and `max_link_width`, present since Linux 4.13.
3. Map the GT/s value to a generation with the exact table CPU-X uses: 2.5, 5, 8, 16, 32, 64 to generations 1 through 6.
4. Format as `PCIe %s (current) / %s (max)` with each part as `Gen%dx%d`, omitting the maximum when unknown.
5. On Windows, return unavailable with an explanatory detail; do not report the WMI adapter RAM as a link value.

Implemented from the active `pp_dpm_pcie` profile on amdgpu and nouveau, falling back to the four `*_link_*` files, mapped through the 2.5/5/8/16/32/64 GT/s generation table and formatted `PCIe Gen%dx%d (current) / Gen%dx%d (max)` with the maximum omitted when unknown. Windows renders `StateUnavailable`.

## Verification

- A `pp_dpm_pcie` fixture asserts the active profile is chosen, not the last line.
- A fixture using the `*_link_*` files asserts the same result.
- A fixture at reduced width on a Gen4 card asserts `Gen4x4`, the case readers actually care about.
- A Windows test asserts `StateUnavailable`.
