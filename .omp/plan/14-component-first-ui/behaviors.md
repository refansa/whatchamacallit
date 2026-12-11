# Behaviors for the master-detail layout

This page records the current keymap and the chosen master-detail behavior. The rejected A and B behavior matrix is archived in [layouts.md](../archive/14-component-first-ui/layouts.md). The mockups cover all nine tabs; the behavior does not vary by tab.

## Current baseline

The current TUI has four keymap profiles. The table lists the default arrows profile first, then the other three.

| Action | Arrows | Emacs | Inverted-T | Vim |
| --- | --- | --- | --- | --- |
| Previous tab | `left` | `ctrl+b` | `j` | `h` |
| Next tab | `right` | `ctrl+f` | `l` | `l` |
| Half page up | `up` | `ctrl+p` | `i` | `k` |
| Half page down | `down` | `ctrl+n` | `k` | `j` |
| Scroll to top | `home` | `home` | `home` | `home` |
| Scroll to bottom | `end` | `end` | `end` | `end` |
| Toggle help | `h` | `?` | `?` | `?` |
| Start or stop the bench | `enter` | `enter` | `enter` | `enter` |
| Cycle the bench mode | `m` | `m` | `m` | `m` |
| Cycle the cache test | `t` | `t` | `t` | `t` |
| Quit | `q`, `esc`, `ctrl+c` | `q`, `esc`, `ctrl+c` | `q`, `esc`, `ctrl+c` | `q`, `esc`, `ctrl+c` |

Mouse wheel scrolls the viewport. Mouse clicks select a tab, a bench control, or a cache test where the current view supports it. Resize reflows the chrome and clips the viewport. The footer shows the active selection and the help and quit hints; the help overlay lists the full keymap.

## Master and detail

The chosen layout drops the four keymap profiles and uses one stock keymap. The profiles conflict with the table keys, especially `h` for help in the arrows profile and `h` for previous tab in the vim profile. The table has `Field` and `Value` columns; it has no native section support, so section labels become separator rows.

| Input | Action |
| --- | --- |
| `left`, `right` | Previous or next tab |
| `up`, `down` | Previous or next field row, skipping section rows |
| `pgup`, `pgdown` | Page the table |
| `home`, `end` | First or last field row |
| `enter` | Toggle the detail pane at wide widths; open or close the overlay at narrow widths |
| `b` | Start or stop the bench |
| `m` | Cycle the bench mode |
| `t` | Cycle the cache test |
| `?` | Toggle help |
| `esc` | Close help, then the detail overlay; do not quit |
| `q`, `ctrl+c` | Quit |

Mouse behavior:

| Input | Action |
| --- | --- |
| Click a tab | Switch to that tab and reset the table cursor |
| Click a table row | Select the nearest field row |
| Wheel over the table | Scroll the table |
| Wheel over the detail overlay | Scroll the overlay |
| Resize | Recompute the shell and the 90-body-column breakpoint |

At 40 columns, the table takes the full body width and the detail pane is hidden until `enter` opens the overlay. At 90 body columns or wider, the table is 54 columns and the detail pane takes the rest. The selected row uses the accent background and a `▸` marker; the active tab uses `●`. The header shows the tab name and the clock.

## Corpus effects

| Layout | Old visual corpus | New tests |
| --- | --- | --- |
| C | Not applicable | Semantic tab, field, and action tests, plus master-detail goldens |

Semantic parity means the same tabs, fields, value states, selection, and action results. It does not mean the same bytes. The old corpus can remain only if a `classic` mode stays, and this plan does not recommend that.
