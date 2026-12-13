---
name: no-readme-edits
description: "Forbid any change to the root README.md unless the user explicitly asks for it in the current request"
condition: "(?s).+"
scope:
  - "tool:write(README.md)"
  - "tool:edit(README.md)"
---

`README.md` is off limits. Do not create, overwrite, reformat, or extend it, and do not add usage examples, flags, or links to it.

Only an explicit instruction in the current request permits an edit, and a general task such as adding a feature or documenting it does not count. When a change would belong in the README, put the explanation in the chat reply or in `docs/`, and name the README lines the user may want to add themselves.
