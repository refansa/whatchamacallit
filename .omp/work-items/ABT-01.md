# ABT-01: Version, author, and site

**Section:** About tab · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-07 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

Three static rows in the About tab, filled from build metadata rather than from hardware. The interesting part is that the version must be overridable at link time so a release build reports its tag without editing a constant.

## How to do it

1. Define `internal/version` variables set through `-ldflags -X`, keeping the existing package path so the Cobra version flag keeps working.
2. Add the author and site as constants next to the version, since they do not change per build.
3. Render them in the About frame through the model, with the labels CPU-X uses: `Version`, `Author`, `Site`.
4. Make the values testable by exposing them as functions rather than package variables read directly.

## Verification

- A test builds with `-ldflags -X` and asserts the rendered version changes.
- A default build asserts the development version string appears.
- The dump’s About frame matches the `--version` banner on the version line.
