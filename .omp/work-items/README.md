# Work items

One file per item tracked in a plan file. The parity items are tracked in [09-work-breakdown.md](../plan/09-work-breakdown.md); the Windows WMI and CI/CD items are tracked in [11-internal-wmi.md](../plan/11-internal-wmi.md) and [12-ci-cd.md](../plan/12-ci-cd.md); the first TUI replacement is tracked in [13-charm-tui.md](../plan/13-charm-tui.md); the master-detail replacement is tracked in [15-master-detail-ui.md](../plan/15-master-detail-ui.md); the first Windows audit is tracked in [16-windows-runtime.md](../plan/16-windows-runtime.md). Each file opens with the item section, milestone, status, and dependencies, then explains what the item is, how to build it, and how to prove it works.

## Naming

`<PREFIX>-<NN>.md`, where the prefix is the area and the number is the order within that area.

| Prefix | Area | Files |
| --- | --- | --- |
| PLT | Platform foundations | 16 |
| CPU | CPU tab | 20 |
| CAC | Caches tab | 4 |
| MB | Motherboard tab | 9 |
| MEM | Memory tab | 8 |
| SYS | System tab | 6 |
| GPU | Graphics tab | 14 |
| BEN | Bench tab | 4 |
| ABT | About tab | 3 |
| WMI | Windows WMI query | 3 |
| WIN | Windows runtime | 9 |
| CI | GitHub Actions CI/CD | 6 |
| EXTEND | Post-parity extensions | 1 |
| ISSUES | Audit follow-ups | 7 |
| TUI | Charm TUI replacement | 22 |
| MD | Component-first master-detail TUI | 15 |
| | Total | 147 |

## Status values

The status line is edited in place as work lands. The five values match the breakdown file:

- **open**: no code yet
- **partial**: one OS done, or the fallback path only
- **done**: the field renders on both target OSes, or is deliberately unavailable with the reason recorded
- **blocked**: waiting on hardware or a decision the plan flags
- **rejected**: the maintainer declined the item, so it is not built and not scheduled again

## Where to start

Read the critical path in [09-work-breakdown.md](../plan/09-work-breakdown.md) before opening a file. `PLT-01` through `PLT-04` gate every field item, and `PLT-05` gates the three privileged ones. The WMI and CI items are infrastructure and do not block the parity path. The first TUI replacement starts at `TUI-01`; the master-detail replacement starts at `MD-01`. Both are independent of the parity path until they cut `cmd/tui` over. The Windows audit starts at `WIN-04`; `WIN-04` through `WIN-06` make the Windows test and lint lanes trustworthy before the job in `CI-02` can go green.

## Rules that apply to every item

A change is not done until the verification bullets at the bottom of its file pass. Two properties matter more than the field itself: the value must degrade to unknown or unavailable rather than aborting the command, and a test must fail when the field disappears. An item with no such test is open regardless of what the code does.
