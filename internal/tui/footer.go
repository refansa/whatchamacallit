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

import "fmt"

const footerGap = 2

func (m *Model) footerString() string {
	if m.width <= 0 {
		return ""
	}
	head := fmt.Sprintf(
		"type %d  core %d  stick %d  gpu %d",
		m.selection.Type,
		m.selection.Core,
		m.selection.Stick,
		m.selection.GPU,
	)
	if maximum := m.scrollMaximum(); maximum > 0 {
		head += fmt.Sprintf("  scroll %d/%d", m.viewport.YOffset(), maximum)
	}
	tail := bindingLabel(m.keys.Help) + " help  " + bindingLabel(m.keys.Quit) + " quit"
	gap := m.width - styleWidth(head) - styleWidth(tail) - screenMargin
	line := head
	if gap > 0 {
		line += spaces(gap) + tail
	} else {
		line += spaces(footerGap) + tail
	}
	line = spaces(screenMargin) + line
	return m.styles.Footer.Render(truncate(line, m.width))
}
