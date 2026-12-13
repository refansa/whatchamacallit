# Fixtures

Every capture under a package `testdata` directory is read by a test in that package, and the cross-package captures live in `internal/testdata`. Two rules keep them useful:

1. A parser has a test that reads a captured file, not a hand-built string, so the parser is proven against the shape the source actually emits.
2. Every parse path with a fallback has a second fixture where the fallback fires, so the degraded shape is pinned too.

Binary captures use `.bin`; text captures use `.txt` with LF endings. Goldens are written by `internal/testutil.AssertGolden` and rewritten with `go test ./… -update`.

`expected-known.txt` lists the fields the parity job expects to be populated. Each line is `Tab|Frame|Label|scope`, where scope is `always` for a field every host has or `hardware` for one that only appears when the machine has the source. A row that names a field no collector emits fails the test in `internal/testutil`.
