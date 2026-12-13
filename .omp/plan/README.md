# Parity plan: whatchamacallit → CPU-X → CPU-Z

This directory records what `whatchamacallit` has today, what CPU-X 5.4.1 exposes, what CPU-Z 3.02.1 exposes, and the gap between them. The goal is full CPU-X parity first, on Windows and Linux, then a documented delta toward CPU-Z.

## How the research was done

Every CPU-X claim below comes from the source tree at commit `bef2c44` (tag `v5.4.1`, 2026-09-27):

```text
git clone --depth 1 https://github.com/TheTumultuousUnicornOfDarkness/CPU-X.git /tmp/cpu-x
```

Every CPU-Z claim comes from four artifacts, because CPU-Z is closed source:

- the official product page and change history at <https://www.cpuid.com/softwares/cpu-z.html>
- the official CPU-Z User Guide PDF, mirrored at <https://storage-asset.msi.com/file/pdf/CPU_Z_User_Guide_EN.pdf>
- two real CPU-Z TXT reports (1.73 and 2.15) and two real HTML reports (2.05 and a DDR5 machine)
- two independent tab walkthroughs, <https://www.techradar.com/how-to/how-to-use-cpu-z> and <http://www.cpuz.info/guide/how-to-read-cpu-z-tabs>

Report files carry more detail than the UI, so they anchor the field lists. The UI tab names anchor the grouping.

## Reading order

| File | Answers |
| --- | --- |
| [01-current-state.md](01-current-state.md) | What does `whatchamacallit` actually ship today, file by file? |
| [02-cpu-x-reference.md](02-cpu-x-reference.md) | What does CPU-X 5.4.1 expose, from which data source, per tab and per OS? |
| [03-cpu-z-reference.md](03-cpu-z-reference.md) | What does CPU-Z 3.02.1 expose, and what does its report contain? |
| [04-gap-cpux.md](04-gap-cpux.md) | Field-by-field: what is missing from `whatchamacallit` to match CPU-X? |
| [05-gap-cpuz.md](05-gap-cpuz.md) | Field-by-field: what CPU-X lacks that CPU-Z has? |
| [06-architecture.md](06-architecture.md) | What Go package layout, interfaces, and permission model carry that data? |
| [07-roadmap.md](07-roadmap.md) | In what order do we build it, and what proves each milestone? |
| [08-verification.md](08-verification.md) | How do we prove parity mechanically instead of trusting the tests? |
| [09-work-breakdown.md](09-work-breakdown.md) | What are the 79 individual work items, one per gap row? |

## Supporting plans

[11-internal-wmi.md](11-internal-wmi.md) replaces the external WMI wrapper with an in-package thermal query. Its work items are infrastructure and are excluded from the parity total.

[12-ci-cd.md](12-ci-cd.md) adds GitHub Actions for CI, Windows verification, cross-builds, and tag-driven releases. Its items are infrastructure and are excluded from the parity total.

[13-charm-tui.md](13-charm-tui.md) replaces the full-screen interface with Bubble Tea, Lip Gloss, and Bubbles. Its items are infrastructure and are excluded from the parity total.

[14-component-first-ui.md](14-component-first-ui.md) records the chosen master-detail layout. Rejected layouts A and B are archived in [archive/14-component-first-ui](archive/14-component-first-ui/README.md).

[15-master-detail-ui.md](15-master-detail-ui.md) replaces the current TUI with layout C, master and detail. Its items cover the table, detail pane, metadata, keymap, cutover, and verification.

[16-windows-runtime.md](16-windows-runtime.md) records the first native Windows run: the SMBIOS parser failure, the cache clock, the red test and lint lanes, and the Windows-only output gaps. Its items are infrastructure and are excluded from the parity total.


## Scope statement

CPU-X parity is the target. That means the same eight tabs, the same fields, the same three output modes (`--gtk` equivalent, `--ncurses` equivalent, `--dump`), the same CLI surface, daemon-backed privileged reads, and translations. CPU-X supports Linux and FreeBSD. `whatchamacallit` targets Linux and Windows, so this plan maps each Linux source CPU-X uses onto a Windows source with equal or better output, and calls out the ones Windows cannot match without a kernel driver.

CPU-Z parity is a later target. [05-gap-cpuz.md](05-gap-cpuz.md) records the delta so the architecture in [06-architecture.md](06-architecture.md) does not paint us into a corner.

## Two facts that shape everything

CPU-X is archived. The lead developer ended the project, and the repository states that new issues are not accepted. There is no upstream to follow, so CPU-X 5.4.1 is a frozen specification, not a moving target.

CPU-X reads privileged data through a root daemon that it starts via Polkit. On Linux those reads are MSRs, DMI/SMBIOS, PCI config space, and sysfs entries that need root. Windows has no Polkit equivalent and no user-mode MSR access, so the parity design in [06-architecture.md](06-architecture.md) isolates privileged reads behind one interface and degrades one field at a time, never one tab at a time.
