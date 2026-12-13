# Tooling deviations

## The unused-constant gate is a test, not a linter

**Item**: none; requested after two dead constants slipped through review.

**Asked**: make the linter catch unused constants inside `const` groups.

**Shipped**: `internal/lint`, a repository-wide AST check that runs as a Go test from `task lint`, because golangci-lint's `unused` analyzer does not report an unused constant inside a group even though it reports a standalone one and an unused variable in a group.

**Why**: the analyzer has no setting for this, and a golangci-lint module plugin would need a second binary built against its internals. The measurement and the full rationale are in [the unused-constant check](../../docs/unused-constants.md).

**Risk**: the check counts identifier names, so a same-named field or label can mask a dead constant. It cannot produce a false positive in a package that compiles.

## CI-02: the Windows test and lint lanes are red before the job exists

**Item**: CI-02 (open), the Windows CI job.

**Asked**: build, vet, format, and test the Windows target natively.

**Shipped**: no workflow yet. The first Windows checkout records what the job will meet.

**Why**: `task test` fails 10 tests in 4 packages. The checkout has `core.autocrlf=true` and the repository has no `.gitattributes`, so Git reports `i/lf w/crlf` and the render and TUI golden corpora compare `\r` against LF. `internal/collect/graphics_test.go` asserts Linux semantics while `graphics_windows_test.go` asserts the Windows ones, and both run. `task lint` exits 1 with 23 findings: 9 unused from Linux-only helpers under Windows build tags, 9 errcheck in Windows files, 2 errorlint in Windows readers, and 3 gofmt. `gofmt -l` flags all 311 Go files because of the checkout.

**Risk**: the CI-02 job as planned fails on a clean Windows checkout until `.gitattributes`, GOOS gating, and the lint splits land.
