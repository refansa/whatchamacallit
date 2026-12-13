# WIN-04: Force LF in the checkout

**Section:** Windows runtime · **Milestone:** Windows runtime · **Status:** done
**Depends on:** - · **Index:** [16-windows-runtime.md](../plan/16-windows-runtime.md)

## What this is

The repository has no `.gitattributes`, so a Windows checkout with `core.autocrlf=true` converts every text file to CRLF. `git ls-files --eol` reports `i/lf w/crlf`, the render and TUI golden corpora compare `\r` against LF, and `gofmt -l` flags all 311 Go files. This is the first thing to fix because it makes every other Windows test result untrustworthy.

## How to do it

1. Add a root `.gitattributes` with `* text=auto eol=lf` and `*.bin binary`.
2. Run `git add --renormalize .` so the index keeps LF and the working tree is normalized.
3. Leave the commit to the repository owner; the item ends with the files staged.
4. Add the LF requirement to the README development section only if a tool writes CRLF despite the attributes.

Implemented: `.gitattributes` sets `* text=auto eol=lf` and marks `*.bin` and the image formats binary. The checkout was converted in place over the files that `git ls-files --eol` reported as `w/crlf`; the index already held LF blobs, so no content changed. `gofmt -l .` and the CRLF count are both clean, and `task test` passes. The worktree-only conversion is recorded in [the Windows runtime deviations](../deviations/windows-runtime.md).

## Verification

- On a Windows clone with `core.autocrlf=true`, `git ls-files --eol` shows `w/lf` for `internal/render/testdata/golden/report.json` and `internal/tui/testdata/master-detail/100x40/cpu-normal.txt`.
- `go test ./internal/render ./internal/tui` passes.
- `test -z "$(gofmt -l .)"` passes.
- The binary fixtures in `pkg/dmi/testdata`, `pkg/cpuid/testdata`, and `pkg/hwmon/testdata` hash the same as the index after a fresh clone.
