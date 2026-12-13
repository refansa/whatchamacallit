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

const (
	defaultWidth   = 80
	defaultHeight  = 24
	quitKey        = "q"
	interruptKey   = "ctrl+c"
	refreshDefault = time.Second
	benchDefault   = 250 * time.Millisecond
)

var _ tea.Model = (*Model)(nil)

type Model struct {
	data          *model.Data
	collectors    []model.Collector
	selection     model.Selection
	tabs          []model.Tab
	tabIndex      int
	styles        *Styles
	masterKeys    KeyMap
	showHelp      bool
	masterTable   *masterTable
	masterTab     string
	masterWidth   int
	masterHeight  int
	detailVisible bool
	detailOverlay bool
	pendingStop   bool
	request       uint64
	benchTicking  bool
	focused       bool
	refresh       time.Duration
	benchInterval time.Duration
	platform      platform
	now           func() time.Time
	width         int
	height        int
}

func newModel(data *model.Data, collectors []model.Collector, selection model.Selection, refresh time.Duration) *Model {
	if data == nil {
		data = &model.Data{}
	}
	if refresh <= 0 {
		refresh = refreshDefault
	}
	m := &Model{}
	m.data = data
	m.collectors = collectors
	m.selection = selection
	m.tabs = model.OrderedTabs(data)
	m.refresh = refresh
	m.benchInterval = benchDefault
	m.now = time.Now
	m.focused = true
	m.detailVisible = true
	m.width = defaultWidth
	m.height = defaultHeight
	m.styles = DefaultStyles()
	m.masterKeys = *masterKeyMap()
	return m
}

func New(data *model.Data, collectors []model.Collector, selection model.Selection, refresh time.Duration) *Model {
	m := newModel(data, collectors, selection, refresh)
	m.platform = currentPlatform()
	return m
}

func (m *Model) SetTab(name string) {
	for index, tab := range m.tabs {
		if tab.Name == name {
			m.setMasterTab(index)
			return
		}
	}
}

func (m *Model) SetStyles(styles *Styles) {
	if styles != nil {
		m.styles = styles
	}
}

func (m *Model) Init() tea.Cmd {
	return m.refreshTick()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m.updateMaster(msg)
}

func (m *Model) View() tea.View {
	view := tea.NewView(m.masterDetailView())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.ReportFocus = true
	view.WindowTitle = "whatchamacallit: " + m.currentTab().Name
	return view
}

func (m *Model) currentTime() time.Time {
	if m.now == nil {
		return time.Now()
	}
	return m.now()
}

func (m *Model) currentTab() model.Tab {
	if len(m.tabs) == 0 {
		return model.Tab{}
	}
	index := m.tabIndex
	if index < 0 || index >= len(m.tabs) {
		index = 0
	}
	return m.tabs[index]
}
