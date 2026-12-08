# ABT-02: License name, copyright, and warranty text

**Section:** About tab · **Milestone:** M9 · **Status:** done
**Depends on:** ABT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Static legal text in the About tab. CPU-X prints the copyright line, the license name, and a warranty disclaimer. This item adds the same three rows and keeps the text in one place so it cannot drift from the LICENSE file.

## How to do it

1. Add the three strings to `internal/version` or a small `internal/legal` package, sourced from the repository LICENSE header.
2. Render them as three labels in the License frame, preserving the line breaks where CPU-X has them.
3. Add a test that reads the repository LICENSE file and asserts the license name matches, so a relicensing cannot leave the About tab stale.

## Verification

- A golden dump asserts the three strings exactly.
- The consistency test fails if `LICENSE` names a different license than the About tab.
