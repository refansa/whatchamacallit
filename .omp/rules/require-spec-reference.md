---
name: require-spec-reference
description: "Ask for a Reference documentation header when a Go edit introduces a non-obvious hex constant, ABI value, layout, or Windows registry access"
condition:
  - "(?m)0x[0-9A-Fa-f]{3,}"
  - "(?m)Reg(OpenKeyEx|QueryValueEx|CloseKey|CreateKeyEx)"
  - "(?m)registry\\.OpenKey"
  - "(?m)HKEY_LOCAL_MACHINE"
  - "(?m)CurrentControlSet"
scope: ["tool:write(*.go)", "tool:edit(*.go)"]
repeatMode: always
---

When a number encodes external knowledge such as an ioctl, CPUID leaf or bit field, MSR index, protocol tag, registry offset, or ABI struct field, add a block above the declaration. The same applies to Windows registry access through `HKEY_LOCAL_MACHINE`, `CurrentControlSet`, `RegOpenKeyEx`, `RegQueryValueEx`, or `registry.OpenKey`.

```go
// Reference documentation:
// https://<official specification or vendor API page>
// https://<convenient copy, optional>
```

Prefer an official source first, then a convenient copy. If the file already has the header covering that value, or the hex value is test data, the reminder does not apply.
