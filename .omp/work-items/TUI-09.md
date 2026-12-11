# TUI-09: Four keymaps as Bubbles bindings

**Section:** TUI replacement · **Milestone:** M1 · **Status:** done
**Depends on:** TUI-02 · **Index:** [13-charm-tui.md](../plan/13-charm-tui.md)

## What this is

The four keymaps are currently a hand-written `binding` struct, a switch over tcell key codes, and a separate help list. This item turns them into `key.Binding` sets that drive matching, the footer, and the help panel from one source.

## How to do it

1. Define `KeyMap` in `internal/tui/keys.go` with fields for left, right, up, down, scroll top, scroll bottom, help, quit, toggle, mode, and test.
2. Build the arrows, emacs, inverted-t, and vim maps with `key.NewBinding(key.WithKeys(...), key.WithHelp(...))`. Use Bubble Tea key names such as `left`, `right`, `up`, `down`, `home`, `end`, `enter`, `esc`, `ctrl+c`, `ctrl+b`, `ctrl+f`, `ctrl+p`, `ctrl+n`, `h`, `j`, `k`, `l`, `i`, `m`, `t`, `q`, and `?`.
3. Add a display-label mapping that preserves today's spellings: `Left`, `Right`, `Up`, `Down`, `Home`, `End`, `Enter`, `Esc`, `Ctrl-B`, `Ctrl-F`, `Ctrl-P`, `Ctrl-N`, and the bare runes. The footer and help panel use this mapping, not the raw key string.
4. Match with `key.Matches(msg, binding)`. Keep the current modifier behavior: the four maps define exact key sequences and do not add Alt combinations.
5. Resolve the `--keymap` value with a lookup that returns a typed error for an unknown name, reusing `ErrKeymap`. Unknown names fail before the program starts.
6. Keep quit as `q`, `esc`, and `ctrl+c` in every map.

## Verification

- Each map reports the same tab, scroll, help, and quit keys as the tcell implementation.
- A table test sends every defined key through `key.Matches` and asserts exactly one binding fires where one is expected.
- The label mapping reproduces the current footer and help text for all four maps.
- An unknown keymap returns `ErrKeymap` and does not construct a model.
- `GOMAXPROCS=2 nice -n 19 go test -p 1 -parallel 1 ./internal/tui -count=1` passes.
