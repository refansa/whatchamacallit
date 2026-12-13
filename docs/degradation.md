# Degradation states

Every value carries one of three states. The state says why a value is missing, not only that it is.

| State | Meaning | Tree, table, and HTML | JSON |
| --- | --- | --- | --- |
| Known | The source produced a reading. | The value. | `value` populated |
| Unknown | A read failed on this run. | `?` | `state` is `unknown`, `detail` carries the reason |
| Unavailable | The platform or source does not exist here. | `—` | `state` is `unavailable`, `detail` carries the reason |

The TUI detail pane shows the same `Detail` text on its own line when a value has one. A collector that fills a whole tab after a failed read uses `Unavailable` rows when the source is absent from the platform, and returns the error so the command can report it.
