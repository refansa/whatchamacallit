# Master-detail mockups

This directory holds the chosen layout C, master and detail. It has a `100x40` and a `40x16` directory, and each size directory contains one file per tab: `cpu.txt`, `caches.txt`, `motherboard.txt`, `memory.txt`, `system.txt`, `graphics.txt`, `bench.txt`, `about.txt`, and `user.txt`.

The rejected layouts A, sidebar and table, and B, top tabs and table, are archived in [archive/14-component-first-ui](../../archive/14-component-first-ui/README.md). Do not implement them.

The files are not golden tests yet. They show the intended border, title, tab, footer, table, and detail shapes so the layout can be reviewed before code changes. A later work item can turn them into golden tests.

Colors, selection backgrounds, and mouse targets are described in [behaviors.md](../behaviors.md) and [style-notes.md](../style-notes.md), because plain text cannot show them. Trailing spaces are trimmed, and each file has exactly the stated number of lines and a maximum line width equal to the stated width.
