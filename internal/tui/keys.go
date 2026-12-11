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
	"charm.land/bubbles/v2/key"
)

var keyLabels = map[string]string{
	"left":   "Left",
	"right":  "Right",
	"up":     "Up",
	"down":   "Down",
	"home":   "Home",
	"end":    "End",
	"pgup":   "PgUp",
	"pgdown": "PgDown",
	"enter":  "Enter",
	"esc":    "Esc",
}

type KeyMap struct {
	Left     key.Binding
	Right    key.Binding
	Up       key.Binding
	Down     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Top      key.Binding
	Bottom   key.Binding
	Help     key.Binding
	Quit     key.Binding
	Close    key.Binding
	Detail   key.Binding
	Bench    key.Binding
	Mode     key.Binding
	Test     key.Binding
}

func masterKeyMap() *KeyMap {
	mapping := &KeyMap{}
	mapping.Left = key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("Left", "previous tab"),
	)
	mapping.Right = key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("Right", "next tab"),
	)
	mapping.Up = key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("Up", "previous row"),
	)
	mapping.Down = key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("Down", "next row"),
	)
	mapping.PageUp = key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("PgUp", "page up"),
	)
	mapping.PageDown = key.NewBinding(
		key.WithKeys("pgdown"),
		key.WithHelp("PgDown", "page down"),
	)
	mapping.Top = key.NewBinding(
		key.WithKeys("home"),
		key.WithHelp("Home", "first row"),
	)
	mapping.Bottom = key.NewBinding(
		key.WithKeys("end"),
		key.WithHelp("End", "last row"),
	)
	mapping.Detail = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("Enter", "toggle detail"),
	)
	mapping.Bench = key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "start / stop bench"),
	)
	mapping.Mode = key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "cycle bench mode"),
	)
	mapping.Test = key.NewBinding(
		key.WithKeys("t"),
		key.WithHelp("t", "cycle cache test"),
	)
	mapping.Help = key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	)
	mapping.Close = key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("Esc", "close"),
	)
	mapping.Quit = key.NewBinding(
		key.WithKeys(quitKey, interruptKey),
		key.WithHelp(quitKey, "quit"),
	)
	return mapping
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
