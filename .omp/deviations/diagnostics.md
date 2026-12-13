# Diagnostics deviations

## PLT-10: a process-global logger

**Item**: PLT-10, levelled logging and issue diagnostics.

**Asked**: a small levelled logger, a log file option, and an issue mode that collects the banner, config, field states, and failure reasons.

**Shipped**: `internal/logx` holds the logger, and `logx.Default()` returns the configured instance. Collectors log through that global. The cache measurement logs success at debug and failure at error with source `internal/collect/caches`.

**Why**: every collector would otherwise carry a logger field, and the cache measurement runs in a goroutine created inside the collector, so passing a logger there changes the constructor surface for one call site. The global keeps the change inside the collector and the root command.

**Risk**: a test that swaps the default logger affects the whole process; the cache test restores it with `defer`. Any future parallel test that logs will interleave lines.

## ABT-03: the helper DMI verb is reported by presence

**Item**: ABT-03, version banner with dependency list.

**Asked**: report the privileged helper and its DMI verb.

**Shipped**: `privhelper` reports whether the binary exists next to the running executable, and `privhelper-dmi` reports the read-DMI verb whenever the helper is present.

**Why**: a live handshake needs a running helper and root, which the version command must not require. The protocol version that carries the DMI verb is fixed at build time in `internal/privilege`.

**Risk**: a helper binary from an older protocol version still reports `privhelper-dmi found`. A user with a stale helper will see a verb that the running server may not implement.

## PLT-10: state tokens in the issue file

**Item**: PLT-10, issue diagnostics.

**Asked**: the issue file contains the string `state=unavailable` for fields Windows cannot fill.

**Shipped**: each label renders as `Name: value [unavailable]`, followed by `detail=...` when the value carries one. The banner heads the file, then the resolved config, then the hidden-tab reasons.

**Why**: the same line shape serves the tree, the table, and the TUI detail pane, and a `[state]` suffix reads as a field marker next to the value instead of a second key-value pair.

**Risk**: a script that greps the issue file for `state=unavailable` finds nothing; match `[unavailable]` instead.

## PLT-10: the new flags are help-only

**Item**: PLT-10 and ABT-03, logging flags and the version banner.

**Asked**: both items add user-visible output, and the README is the place a reader looks for runnable examples.

**Shipped**: the flags appear only in `--help` output. An earlier README edit adding them was reverted at the user’s request, and `.omp/rules/no-readme-edits.md` now forbids touching that file without explicit permission.

**Why**: the user treats the README as their own document and wants every edit to be their decision.

**Risk**: a reader who never runs `--help` will not discover `--verbose`, `--debug`, `--log-file`, or `--issue`. The examples belong in the README when the user asks for them.

## PLT-10: the logger moved to log/slog

**Item**: PLT-10, levelled logging.

**Asked**: a levelled logger with a log file and an issue bundle.

**Shipped**: the hand-rolled `internal/logx` is gone; `internal/logging` builds a `slog` logger whose handlers drop the timestamp, lowercase the level, and name `-8` `verbose`. `--log-file` uses `slog.NewMultiHandler` with a warn-only stderr mirror.

**Why**: `log/slog` is in the standard library, its handlers serialize concurrent writes themselves, and `NewMultiHandler` (Go 1.26) replaces the hand-written mirror. The old `SetDefault` wrote the package variable without a lock.

**Risk**: the line shape changed to `level=debug msg="measured levels" source=… levels=31`, so `source` now follows `msg` and call messages carry attributes instead of formatted text. Anything matching the old `msg="measurement failed: …"` spelling has to match `msg="measurement failed"` plus `err=`.
