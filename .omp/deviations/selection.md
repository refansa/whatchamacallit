# Selection deviations

## Unplanned: every frame by default

**Item**: no work item; a user report that only one of two DIMMs appeared.

**Asked**: show every memory stick by default, with the flags narrowing the view.

**Shipped**: `model.AllFrames` (`-1`) is the value that matches every frame of a kind. The `--type`, `--core`, `--stick`, and `--gpu` flags and the config defaults use it. An out-of-range value resets to `-1`, so a bad flag shows everything instead of hiding hardware. `SelectedFrame` returns true for the sentinel, and `selectedCore` reads the first core of the selected type when `--core` is `-1`.

**Why**: `SelectedFrame` compared each frame index against a default of `0`, and the TUI has no key that changes the selection, so sticks and cards past the first could not be reached at all. The data was parsed correctly; the filter hid it.

**Risk**: a config file that sets an explicit index keeps the old narrow view, and the TUI still cannot narrow at runtime, only at launch. `selection.core` of `-1` means the first core for the temperature and clock readings, not one reading per core. `selection.type` of `-1` draws every type frame, while the Count and Clock rows still read the first type.
