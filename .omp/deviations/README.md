# Deviations from the work items

Every implementation that ships something other than what its work item says gets an entry here. The item file records the happy path and its verification; this directory records the places where the source, the platform, or the tooling forced a different answer, so the reason survives the chat session that produced it.

An entry has five lines, in this order:

- **Item**: the stable id and title.
- **Asked**: what the item text specifies.
- **Shipped**: what the code actually does.
- **Why**: the constraint that made the difference, with the evidence if it was measured.
- **Risk**: what a reader should watch for, or `none` when the difference is cosmetic.

Entries are grouped by area, one file per area, newest last. The rule `record-deviations` reminds the agent to add one when a work item is closed with a note that says "not implemented", "instead of", "rather than", "declined", "cross-compiled", or "shells out", and when a deviation is described in prose.

| Area | File | Items |
| --- | --- | --- |
| Graphics | [graphics.md](graphics.md) | GPU-01, GPU-02, GPU-03, GPU-04, GPU-05, GPU-07, GPU-09, GPU-10, GPU-11, GPU-12, GPU-13, GPU-14 |
| Motherboard | [motherboard.md](motherboard.md) | MB-01, MB-08, MB-09 |
| Privileged helper | [privilege.md](privilege.md) | PLT-15 |
| Bench | [bench.md](bench.md) | BEN-01, BEN-02, BEN-03, BEN-04 |
| Diagnostics | [diagnostics.md](diagnostics.md) | PLT-10, PLT-10 slog, ABT-03, README revert |
| TUI | [tui.md](tui.md) | TUI-01, TUI-08, TUI-10, TUI-13, TUI-15, TUI-17, TUI-19, TUI-20 |
| Cache | [cache.md](cache.md) | CAC-03 |
| CPU | [cpu.md](cpu.md) | the codename seed (unplanned) |
| Selection | [selection.md](selection.md) | every frame by default (unplanned) |
| Tooling | [tooling.md](tooling.md) | the unused-constant gate, the Windows test and lint lane |
| Windows runtime | [windows-runtime.md](windows-runtime.md) | the WIN plan scope |
