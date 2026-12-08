---
name: no-magic-numbers
description: "Ask for layout, sizing, padding, timing, and protocol numbers to be named instead of left inline"
condition: "(?m)(<<|>>|<=|>=|==|!=|[+\\-*/%<>])[ \\t]*([3-9]|[1-9][0-9]+)\\b|\\b([3-9]|[1-9][0-9]+)[ \\t]*(<<|>>|<=|>=|==|!=|[+\\-*/%<>])"
scope: ["tool:write(*.go)", "tool:edit(*.go)"]
---

A numeric literal that participates in layout, sizing, padding, spacing, timing, or protocol arithmetic should be a named constant or a derived local variable. The same applies when the number appears in a bounds comparison.

```go
const (
	screenMargin = 1
	frameBorder  = 1
	cellPadding  = 1
)

boxWidth := labelWidth + valueWidth + 2*cellPadding + 2*frameBorder
```

Small structural literals such as `0`, `1`, and `2`, and expected values inside test assertions, may stay inline when naming them would add noise. If the number already has a clear name, the reminder does not apply.
