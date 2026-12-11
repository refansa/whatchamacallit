// MIT License
//
// Copyright (c) 2026 Muhammad Refansa Ali Muzky
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package tui

import (
	"errors"

	"charm.land/bubbles/v2/key"
)

const (
	defaultKeymap = "arrows"
	keymapArrows  = "arrows"
	keymapEmacs   = "emacs"
	keymapInvert  = "inverted-t"
	keymapVim     = "vim"
)

var (
	ErrKeymap = errors.New("unknown keymap")
	keymaps   = map[string]*KeyMap{
		keymapArrows: newKeyMap(
			"left",
			"right",
			"up",
			"down",
			"h",
		),
		keymapEmacs: newKeyMap(
			"ctrl+b",
			"ctrl+f",
			"ctrl+p",
			"ctrl+n",
			"?",
		),
		keymapInvert: newKeyMap(
			"j",
			"l",
			"i",
			"k",
			"?",
		),
		keymapVim: newKeyMap(
			"h",
			"l",
			"k",
			"j",
			"?",
		),
	}
	keyLabels = map[string]string{
		"left":   "Left",
		"right":  "Right",
		"up":     "Up",
		"down":   "Down",
		"home":   "Home",
		"end":    "End",
		"enter":  "Enter",
		"esc":    "Esc",
		"ctrl+b": "Ctrl-B",
		"ctrl+f": "Ctrl-F",
		"ctrl+p": "Ctrl-P",
		"ctrl+n": "Ctrl-N",
		"ctrl+c": "Ctrl-C",
	}
)

type KeyMap struct {
	Left   key.Binding
	Right  key.Binding
	Up     key.Binding
	Down   key.Binding
	Top    key.Binding
	Bottom key.Binding
	Help   key.Binding
	Quit   key.Binding
	Toggle key.Binding
	Mode   key.Binding
	Test   key.Binding
}

func newKeyMap(left, right, up, down, help string) *KeyMap {
	mapping := KeyMap{}
	mapping.Left = key.NewBinding(
		key.WithKeys(left),
		key.WithHelp(keyLabel(left), "previous tab"),
	)
	mapping.Right = key.NewBinding(
		key.WithKeys(right),
		key.WithHelp(keyLabel(right), "next tab"),
	)
	mapping.Up = key.NewBinding(
		key.WithKeys(up),
		key.WithHelp(keyLabel(up), "scroll up"),
	)
	mapping.Down = key.NewBinding(
		key.WithKeys(down),
		key.WithHelp(keyLabel(down), "scroll down"),
	)
	mapping.Top = key.NewBinding(
		key.WithKeys("home"),
		key.WithHelp(keyLabel("home"), "scroll to top"),
	)
	mapping.Bottom = key.NewBinding(
		key.WithKeys("end"),
		key.WithHelp(keyLabel("end"), "scroll to bottom"),
	)
	mapping.Help = key.NewBinding(
		key.WithKeys(help),
		key.WithHelp(keyLabel(help), "toggle help"),
	)
	mapping.Quit = key.NewBinding(
		key.WithKeys(quitKey, escapeKey, interruptKey),
		key.WithHelp(quitKey, "quit"),
	)
	mapping.Toggle = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp(keyLabel("enter"), "start / stop (Bench)"),
	)
	mapping.Mode = key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "cycle test mode"),
	)
	mapping.Test = key.NewBinding(
		key.WithKeys("t"),
		key.WithHelp("t", "cycle cache test"),
	)
	return &mapping
}

func resolveKeymap(name string) (*KeyMap, error) {
	mapping, ok := keymaps[name]
	if !ok {
		return nil, ErrKeymap
	}
	return mapping, nil
}

func bindingLabel(binding key.Binding) string {
	if help := binding.Help(); help.Key != "" {
		return help.Key
	}
	keys := binding.Keys()
	if len(keys) == 0 {
		return ""
	}
	return keyLabel(keys[0])
}

func keyLabel(raw string) string {
	if label, ok := keyLabels[raw]; ok {
		return label
	}
	return raw
}
