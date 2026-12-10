# The unused-constant check

`internal/lint` holds one repository-wide check: an unexported constant that nothing references. It runs as a Go test so it needs no extra binary, and `task lint` calls it after golangci-lint. This page explains why the check exists, what it guarantees, and where it stops.

## Why the linter is not enough

golangci-lint's `unused` analyzer catches most dead declarations but not this one shape. The behaviour was measured with golangci-lint 2.15.0 on a throwaway package that declared a standalone constant, a constant group with used and unused members, and a variable group with an unused member:

| Declaration | Reported by `unused` |
| --- | --- |
| `const standalone = 4` | yes |
| unused `var` inside a `var ( … )` group | yes |
| unused constant inside a `const ( … )` group | no |

That blind spot matters here because constants are written in groups by default in this repository, usually a block of protocol values, sysfs paths, or buffer sizes. Two real cases came out of it. `idSeparator` in `pkg/pci/id.go` and `firstDeviceVendor` in `pkg/pci/names.go` both survived every lint run and were found only because a reader noticed them, after the code that used them had been rewritten. A third, `firmwareTypeBios` in `pkg/sysinfo/windows_uefi.go`, was found by this check on its first run.

The cost of leaving one behind is not the bytes. A named constant advertises a configuration point or a protocol value, so a stale one tells the next reader that the code has a knob it does not have, and a reviewer has to trace the declaration to learn that nothing consumes it. Deleting it is trivial while the change is fresh and a research project a year later.

## What it checks

Every unexported constant in every package must appear at least once outside its own declaration. The check walks the module from `internal/lint`, parses each package's Go files, collects the names declared by `const` blocks, and counts identifier occurrences across all files in the same directory.

Three decisions follow from that:

- Test files are included, in both the internal and external test packages, so a constant used only by a test counts as used.
- Build tags are ignored. A constant referenced only from a `_windows.go` file counts even when the check runs on Linux.
- Exported constants are skipped. They are part of a package API, and an unused one is a judgement call for the caller, not a defect the repository can prove.

`testdata`, `vendor`, `bin`, and directories whose names start with `.` or `_` are not scanned.

## What it does not catch

The check counts names, not references through the type checker, so a same-named field, parameter, or label counts as a use. It can miss a dead constant that shares its name with something else in the package. It cannot invent a finding in a package that compiles, because every identifier in the declaration itself is the only occurrence required to report one.

It also does not check variables or functions. `unused` handles those correctly, so there is nothing to add.

## Running it

`task lint` runs golangci-lint and then the repository-wide case. To run the check alone without saturating the machine:

```bash
GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/lint -run TestRepositoryHasNoUnusedConstants -count=1
```

The fixture case, `TestFindUnusedGroupedConstants`, builds a small package in a temporary directory and asserts the checker reports exactly the grouped and standalone dead constants it should.

## When it fails

The message names the package and the constant. Two outcomes are honest. Delete the constant when nothing needs it. Or give it a consumer, which is usually right when the value documents a protocol or an ABI enum, because then the fix is to use the named value at the place the literal was inlined, not to keep an unused declaration for the comment's sake.
