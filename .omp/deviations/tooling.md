# Tooling deviations

## The unused-constant gate is a test, not a linter

**Item**: none; requested after two dead constants slipped through review.

**Asked**: make the linter catch unused constants inside `const` groups.

**Shipped**: `internal/lint`, a repository-wide AST check that runs as a Go test from `task lint`, because golangci-lint's `unused` analyzer does not report an unused constant inside a group even though it reports a standalone one and an unused variable in a group.

**Why**: the analyzer has no setting for this, and a golangci-lint module plugin would need a second binary built against its internals. The measurement and the full rationale are in [the unused-constant check](../../docs/unused-constants.md).

**Risk**: the check counts identifier names, so a same-named field or label can mask a dead constant. It cannot produce a false positive in a package that compiles.
