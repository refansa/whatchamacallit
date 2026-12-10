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

// Reference documentation:
// https://pkg.go.dev/github.com/gdamore/tcell/v2#EventKey

import "github.com/gdamore/tcell/v2"

type binding struct {
	key       tcell.Key
	char      rune
	modifiers tcell.ModMask
}

func (b binding) matches(event *tcell.EventKey) bool {
	if event.Modifiers()&^tcell.ModCtrl != b.modifiers {
		return false
	}
	if b.key != noKey {
		return event.Key() == b.key
	}
	return event.Key() == tcell.KeyRune && event.Rune() == b.char
}

type keymap struct {
	left         binding
	right        binding
	up           binding
	down         binding
	help         binding
	scrollTop    binding
	scrollBottom binding
	toggle       binding
	mode         binding
	test         binding
}

var keymaps = map[string]keymap{
	"arrows": {
		left: binding{
			key: tcell.KeyLeft,
		},
		right: binding{
			key: tcell.KeyRight,
		},
		up: binding{
			key: tcell.KeyUp,
		},
		down: binding{
			key: tcell.KeyDown,
		},
		help: binding{
			char: 'h',
		},
		scrollTop: binding{
			key: tcell.KeyHome,
		},
		scrollBottom: binding{
			key: tcell.KeyEnd,
		},
		toggle: binding{
			key: tcell.KeyEnter,
		},
		mode: binding{
			char: 'm',
		},
		test: binding{
			char: 't',
		},
	},
	"emacs": {
		left: binding{
			key: tcell.KeyCtrlB,
		},
		right: binding{
			key: tcell.KeyCtrlF,
		},
		up: binding{
			key: tcell.KeyCtrlP,
		},
		down: binding{
			key: tcell.KeyCtrlN,
		},
		help: binding{
			char: '?',
		},
		scrollTop: binding{
			key: tcell.KeyHome,
		},
		scrollBottom: binding{
			key: tcell.KeyEnd,
		},
		toggle: binding{
			key: tcell.KeyEnter,
		},
		mode: binding{
			char: 'm',
		},
		test: binding{
			char: 't',
		},
	},
	"inverted-t": {
		left: binding{
			char: 'j',
		},
		right: binding{
			char: 'l',
		},
		up: binding{
			char: 'i',
		},
		down: binding{
			char: 'k',
		},
		help: binding{
			char: '?',
		},
		scrollTop: binding{
			key: tcell.KeyHome,
		},
		scrollBottom: binding{
			key: tcell.KeyEnd,
		},
		toggle: binding{
			key: tcell.KeyEnter,
		},
		mode: binding{
			char: 'm',
		},
		test: binding{
			char: 't',
		},
	},
	"vim": {
		left: binding{
			char: 'h',
		},
		right: binding{
			char: 'l',
		},
		up: binding{
			char: 'k',
		},
		down: binding{
			char: 'j',
		},
		help: binding{
			char: '?',
		},
		scrollTop: binding{
			key: tcell.KeyHome,
		},
		scrollBottom: binding{
			key: tcell.KeyEnd,
		},
		toggle: binding{
			key: tcell.KeyEnter,
		},
		mode: binding{
			char: 'm',
		},
		test: binding{
			char: 't',
		},
	},
}
