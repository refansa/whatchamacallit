---
description: "Ask for a .omp/deviations entry whenever a work item ships something other than its text, or a deviation is reported in prose"
condition:
  - (?i)\bImplemented\b[^\n]*\b(not implemented|instead of|rather than|declined|cross-compiled|shells? out|does not use|no (wmi|dxgi|cgo))\b
  - (?i)\bdeviation(s)?\b
scope:
  - "tool:write(.omp/work-items/*.md)"
  - "tool:edit(.omp/work-items/*.md)"
  - text
repeatMode: after-gap
interruptMode: never
---

A deviation belongs in the repository, not only in the reply. When a work item ships something other than what its text says, or an implementation choice needs a reader's attention later, write an entry under `.omp/deviations/<area>.md` before finishing the turn. Use the five fields from `.omp/deviations/README.md`: Item, Asked, Shipped, Why, Risk. Create a new area file when none fits, and add it to the table in the README.

This covers a named source that was not used, a Windows row closed as unavailable, a path that is cross-compiled but never run, a probe that shells out instead of linking, and a protocol or default that changed for a reason the item does not state. Keep the entry factual: what the item asked, what shipped, the constraint that caused the difference, and what a reader should watch for. The chat summary you are about to write is not durable; this file is what a future reader checks when the behaviour surprises them.
