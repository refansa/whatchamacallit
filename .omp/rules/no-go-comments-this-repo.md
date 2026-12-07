---
name: no-go-comments-this-repo
description: "Forbid new Go code comments in this repository, exempting only the MIT license header on new files"
condition: "(?m)^// (?!MIT License|Copyright|Permission is hereby granted|of this software|in the Software without|to use, copy|copies of the|furnished to do so|The above copyright|THE SOFTWARE|AUTHORS OR|LIABILITY,|OUT OF OR|IMPLIED,|FITNESS FOR|WHETHER IN|ARISING FROM|SOFTWARE\\.)"
scope: ["tool:write(*.go)", "tool:edit(*.go)"]
---

This repository forbids code comments. Do not add package comments, doc comments on types, functions, or fields, or inline comments, unless the user explicitly asks for comments in the current request. `AGENTS.md` states the rule: never comment on code unless explicitly asked.

The MIT license header at the top of every `.go` file is pre-existing and allowed, including when you create a new file and must reproduce it. Leave an existing header untouched and do not treat its presence as permission to add any other comment.

Express intent through names, small functions, and types. Put any explanation the user needs in the chat reply, not in the file. If you already added a comment, remove it in the same turn and say that you did.