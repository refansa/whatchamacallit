---
name: no-reference-tools-in-code
description: "Forbid CPU-X and CPU-Z references in Go source, while leaving documentation free to name them"
condition: "(?i)\\bcpu[-_ ]?[xz]\\b"
scope: ["tool:write(*.go)", "tool:edit(*.go)"]
---

Go source in this repository is a clean-room implementation. Do not name CPU-X or CPU-Z in strings, identifiers, or test data written into `.go` files.

Describe behaviour on its own terms: a tree report, a table, a label. Documentation under `.omp/` and `README.md` may name them.

If you already introduced such a reference, remove it in the same turn and say that you did.
