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
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

type refreshMsg struct{}

func (m *Model) refreshTick() tea.Cmd {
	return tea.Tick(m.refresh, func(time.Time) tea.Msg {
		return refreshMsg{}
	})
}

func (m *Model) collectActive() tea.Cmd {
	tab := m.currentTab().Name
	collectors := collectorsForTab(m.collectors, tab)
	if len(collectors) == 0 {
		return nil
	}
	m.request++
	return collectCmdID(m.data, collectors, tab, m.request)
}

func (m *Model) applyCollected(msg collectedMsg) {
	if msg.tab != m.currentTab().Name || msg.id != m.request {
		return
	}
	m.data = msg.data
	m.reconcileTabs()
	m.syncViewport()
}

func (m *Model) reconcileTabs() {
	m.tabs = model.OrderedTabs(m.data)
	if len(m.tabs) == 0 {
		m.tabIndex = 0
		return
	}
	if m.tabIndex < 0 {
		m.tabIndex = 0
	}
	if m.tabIndex >= len(m.tabs) {
		m.tabIndex = len(m.tabs) - 1
	}
}
