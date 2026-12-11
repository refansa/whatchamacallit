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
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func namedKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(
		tea.Key{
			Code: code,
		},
	)
}

func runeKey(value rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(
		tea.Key{
			Text: string(value),
			Code: value,
		},
	)
}

func ctrlKey(value rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(
		tea.Key{
			Code: value,
			Mod:  tea.ModCtrl,
		},
	)
}

func messageForBinding(raw string) tea.KeyPressMsg {
	switch raw {
	case "right":
		return namedKey(tea.KeyRight)
	case "left":
		return namedKey(tea.KeyLeft)
	case "ctrl+f":
		return ctrlKey('f')
	case "ctrl+b":
		return ctrlKey('b')
	default:
		value, _ := utf8.DecodeRuneInString(raw)
		return runeKey(value)
	}
}
