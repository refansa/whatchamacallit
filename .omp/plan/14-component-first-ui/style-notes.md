# Styling notes for the master-detail layout

The mockups are plain text, so they use `●`, `▸`, and rules as stand-ins for color and emphasis. This page records the palette and component styles they represent across all nine tabs of the chosen layout. The palette is a proposal, not a shipped theme.

## Palette

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| Accent | `#7DD3FC` | `#0369A1` | Active tab, selected row, focused border |
| Muted | `#94A3B8` | `#64748B` | Labels, footer, section rules, timestamps |
| Border | `#334155` | `#CBD5E1` | Rounded borders and separators |
| Success | `#4ADE80` | `#15803D` | Healthy values |
| Warning | `#FBBF24` | `#B45309` | Unavailable or degraded values |
| Error | `#F87171` | `#B91C1C` | Unknown values and read failures |

Use `lipgloss.AdaptiveColor` for every token. The terminal background stays the user’s; do not paint a background except the selected row.

## Component styles

| Element | Style |
| --- | --- |
| App header | Bold tab name, muted time |
| Active tab | Bold accent text, `●` marker |
| Inactive tab | Muted text |
| Table header | Bold muted text |
| Section row | Bold muted label with a faint rule |
| Selected row | Accent background, contrasting text, `▸` marker |
| State cell | Muted for `known`, warning for `unavailable`, error for `unknown` |
| Focused pane | Accent border; unfocused panes use the border token |
| Footer | Muted text; the active key is bold |
| Help overlay | Border token, bold title, muted descriptions |

The table header is a real header row, not a section row. Section rows are separator rows or separate tables because `bubbles/table` has no native section support.

## NO_COLOR

When `NO_COLOR` is set, keep every marker and every emphasis. Use reverse video for the selected row, bold for the active tab and section labels, and no foreground color. The `●` and `▸` markers carry the state that color would otherwise carry.

## Why the markers

The active tab and selected row need a non-color cue. `●` marks the active tab, `▸` marks the selected row, and `──` marks a section. A color-only design would lose the focus and selection under `NO_COLOR`, in a monochrome terminal, or for a reader who cannot separate the accent from the border.
