---
name: no-inline-composite-literals
description: "Ask for every non-empty Go composite literal, even a single element, to be split with each element on its own line"
condition:
  - "(?m)\\{[^{}\\n]*,[^{}\\n]*\\}"
  - "(?m)\\b\\w+[ \\t]*:[ \\t]*[^,{}\\n]+,[ \\t]*\\w+[ \\t]*:"
  - "(?m)\\w\\{[^{}\\n]+\\}"
  - "(?m)\\]\\{[^{}\\n]+\\}"
scope: ["tool:write(*.go)", "tool:edit(*.go)"]
repeatMode: always
---

Every non-empty Go composite literal must place each element on its own line, even when there is only one element, with a trailing comma and the closing brace on its own line. This covers slices, maps, and struct values, whether returned, assigned, or nested. It also applies when two keyed fields share a line inside a literal whose braces are already split.

```go
return []model.Collector{
	collect.NewSystem(),
	collect.NewUser(),
}
```

Do not split empty literals like `&model.Data{}`, ordinary function arguments, or `struct` field groups. If every element already owns a line, the reminder does not apply.
