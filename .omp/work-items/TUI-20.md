# TUI-20: Adaptive theme and NO_COLOR

**Section:** TUI replacement · **Milestone:** M2 · **Status:** done
**Depends on:** TUI-04, TUI-14 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The current interface ignores `NO_COLOR` and assumes a dark terminal. Lip Gloss can detect the background and choose a light or dark set, and it can render without color when the user asks. The default look must stay the same before either behavior is added.

## How to do it

1. In `theme.go`, add a `DetectStyles()` path that checks `NO_COLOR` with `os.LookupEnv` before anything else. Presence disables color but keeps attributes such as reverse and faint, since `NO_COLOR` governs color, not emphasis.
2. When color is allowed, call `lipgloss.HasDarkBackground` once at startup and use `lipgloss.LightDark(isDark)` to pick the border, title, and help colors. Cache the result in the model; do not query the terminal during `View`.
3. Keep the default styles identical to TUI-04: plain labels and values, faint separator and footer, reverse active tab. Color is limited to the frame title and help border unless the light theme needs contrast.
4. Allow tests to inject the environment lookup and the dark/light decision, so no test touches a real terminal.
5. Document the behavior in `docs/configuration.md` under the TUI settings, including that `NO_COLOR` is honored and that the default palette is unchanged.

## Verification

- With `NO_COLOR` set to any value, the rendered view contains no SGR color sequences; reverse and faint attributes may remain.
- Without `NO_COLOR`, the default dark output is byte-identical to the TUI-15 goldens after ANSI stripping, and the SGR codes match the pre-change theme.
- The light theme changes only the configured colors, not the layout or text.
- Detection runs once; a test counts the lookups across ten updates and sees one.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
