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
	"strings"

	"github.com/refansa/whatchamacallit/internal/render"
)

const frameGap = 1

func (m *Model) viewportHeight() int {
	return max(m.height-chromeRows, 0)
}

func (m *Model) contentString() string {
	tab := m.currentTab()
	blocks := make([]string, 0, len(tab.Frames))
	for _, frame := range tab.Frames {
		if !render.SelectedFrame(frame, m.selection) {
			continue
		}
		block := renderFrame(frame, m.width, m.styles)
		if block == "" {
			continue
		}
		blocks = append(blocks, indentBlock(block, screenMargin))
	}
	separator := strings.Repeat("\n", frameGap+1)
	return strings.Join(blocks, separator)
}

func (m *Model) syncViewport() {
	m.viewport.SetWidth(max(m.width, 0))
	m.viewport.SetHeight(m.viewportHeight())
	offset := m.viewport.YOffset()
	m.viewport.SetContent(m.contentString())
	offset = max(offset, 0)
	if maximum := m.scrollMaximum(); offset > maximum {
		offset = maximum
	}
	m.viewport.SetYOffset(offset)
}

func (m *Model) scrollMaximum() int {
	return max(m.viewport.TotalLineCount()-m.viewport.VisibleLineCount(), 0)
}

func (m *Model) moveTab(delta int) {
	next := m.tabIndex + delta
	if next < 0 || next >= len(m.tabs) {
		return
	}
	m.tabIndex = next
	m.viewport.GotoTop()
	m.syncViewport()
}

func (m *Model) setTab(name string) {
	for index, tab := range m.tabs {
		if tab.Name == name {
			m.tabIndex = index
			m.viewport.GotoTop()
			m.syncViewport()
			return
		}
	}
}

func (m *Model) viewString() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	lines := []string{
		renderTabBar(m.tabs, m.tabIndex, m.width, m.styles),
		renderSeparator(m.width, m.styles),
		m.viewport.View(),
		m.footerString(),
	}
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	return strings.Join(lines, "\n")
}

func indentBlock(block string, margin int) string {
	lines := strings.Split(block, "\n")
	prefix := spaces(margin)
	for index := range lines {
		lines[index] = prefix + lines[index]
	}
	return strings.Join(lines, "\n")
}
