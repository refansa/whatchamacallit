# Rejected component-first layouts

These layouts were considered before layout C, master and detail, was chosen. Both are rejected and must not be implemented.

## Layout A: Sidebar and table

A `list` sidebar holds the tabs; the table gets 78 of the 96 body columns. The selected row uses `▸`, the active tab uses `●`, and the header shows the tab name and clock. `tab` moves focus between the sidebar and the table. At 40 columns, the sidebar collapses to a top tab strip.

This layout keeps tab context visible, but it spends 17 columns on chrome and adds a focus model. It was rejected because layout C keeps the tab strip global and spends the width on the detail pane instead.

Mockups: [sidebar-table](sidebar-table).

## Layout B: Top tabs and table

A top tab strip holds the tabs, and the table gets the full body width. The table adds a `Source` column and keeps `State`. There is no focus model: `left` and `right` switch tabs, and `up` and `down` move the table cursor.

This layout gives the data the most room, but it has no detail pane. It was rejected because field provenance is in scope and layout C answers it without leaving the tab.

Mockups: [top-tabs-table](top-tabs-table).

## Behavior at rejection

| Input | Layout A | Layout B |
| --- | --- | --- |
| `left`, `right` | Previous or next tab | Previous or next tab |
| `up`, `down` | Previous or next tab in the sidebar; previous or next row in the table | Previous or next row |
| `tab`, `shift+tab` | Move focus between sidebar and table | No action |
| `enter` | Open the selected tab in the sidebar; no action in the table | No action |
| `pgup`, `pgdown` | Page the table | Page the table |
| `home`, `end` | First or last tab in the sidebar; first or last row in the table | First or last row |
| `b` | Start or stop the bench | Start or stop the bench |
| `m` | Cycle the bench mode | Cycle the bench mode |
| `t` | Cycle the cache test | Cycle the cache test |
| `?` | Toggle help | Toggle help |
| `esc` | Close help, then focus the sidebar | Close help |
| `q`, `ctrl+c` | Quit | Quit |

Mouse behavior:

| Input | Layout A | Layout B |
| --- | --- | --- |
| Click a tab | Open it in the sidebar or top strip | Open it in the top strip |
| Click a table row | Select the row | Select the row |
| Wheel over the sidebar | Move the tab list | No sidebar |
| Wheel over the table | Scroll the table | Scroll the table |
| Resize | Collapse the sidebar at 40 columns or narrower | Clamp the table cursor |

Both layouts used one stock keymap and dropped the four keymap profiles. Layout C keeps that decision and moves `enter` to the detail pane.
