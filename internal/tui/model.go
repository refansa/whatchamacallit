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

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	defaultWidth   = 80
	defaultHeight  = 24
	footerRows     = 1
	chromeRows     = chromeHeight + footerRows
	quitKey        = "q"
	escapeKey      = "esc"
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
	viewport      viewport.Model
	help          help.Model
	styles        *Styles
	keys          KeyMap
	showHelp      bool
	pendingStop   bool
	request       uint64
	benchTicking  bool
	focused       bool
	refresh       time.Duration
	benchInterval time.Duration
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
	m.focused = true
	m.width = defaultWidth
	m.height = defaultHeight
	m.viewport = viewport.New(
		viewport.WithWidth(defaultWidth),
		viewport.WithHeight(defaultHeight-chromeRows),
	)
	m.viewport.MouseWheelEnabled = true
	m.help = help.New()
	m.styles = DefaultStyles()
	_ = m.setKeymap(defaultKeymap)
	m.syncViewport()
	return m
}

func New(data *model.Data, collectors []model.Collector, selection model.Selection, keymapName string, refresh time.Duration) (*Model, error) {
	mapping, err := resolveKeymap(keymapName)
	if err != nil {
		return nil, err
	}
	m := newModel(data, collectors, selection, refresh)
	m.keys = *mapping
	return m, nil
}

func (m *Model) SetTab(name string) {
	m.setTab(name)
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
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = typed.Width
		m.height = typed.Height
		m.syncViewport()
	case tea.KeyPressMsg:
		if key.Matches(typed, m.keys.Quit) {
			if runner, ok := m.runningRunner(); ok {
				cmd := quitWithStopCmd(runner)
				return m, cmd
			}
			return m, tea.Quit
		}
		if key.Matches(typed, m.keys.Help) {
			m.showHelp = !m.showHelp
			return m, nil
		}
		switch {
		case key.Matches(typed, m.keys.Left):
			m.moveTab(-1)
			cmd := m.scheduleBenchTick()
			return m, cmd
		case key.Matches(typed, m.keys.Right):
			m.moveTab(1)
			cmd := m.scheduleBenchTick()
			return m, cmd
		case key.Matches(typed, m.keys.Up):
			m.viewport.HalfPageUp()
		case key.Matches(typed, m.keys.Down):
			m.viewport.HalfPageDown()
		case key.Matches(typed, m.keys.Top):
			m.viewport.GotoTop()
		case key.Matches(typed, m.keys.Bottom):
			m.viewport.GotoBottom()
		case key.Matches(typed, m.keys.Toggle):
			cmd := m.toggleRunner()
			return m, cmd
		case key.Matches(typed, m.keys.Mode):
			m.cycleRunnerMode()
		case key.Matches(typed, m.keys.Test):
			cmd := m.cycleTester()
			return m, cmd
		}
	case refreshMsg:
		if !m.focused {
			return m, nil
		}
		collect := m.collectActive()
		refresh := m.refreshTick()
		bench := m.scheduleBenchTick()
		return m, tea.Batch(collect, refresh, bench)
	case collectedMsg:
		m.applyCollected(typed)
	case benchStoppedMsg:
		m.pendingStop = false
		m.benchTicking = false
		cmd := m.collectActive()
		return m, cmd
	case benchTickMsg:
		cmd := m.handleBenchTick()
		return m, cmd
	case tea.BlurMsg:
		m.focused = false
	case tea.FocusMsg:
		m.focused = true
		collect := m.collectActive()
		refresh := m.refreshTick()
		return m, tea.Batch(collect, refresh)
	case tea.MouseMsg:
		switch mouse := typed.(type) {
		case tea.MouseWheelMsg:
			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(mouse)
			return m, cmd
		case tea.MouseClickMsg:
			if mouse.Y == tabBarRow {
				if index := m.tabIndexAt(mouse.X); index >= 0 {
					m.setTab(m.tabs[index].Name)
				}
			}
		}
	}
	return m, nil
}

func (m *Model) View() tea.View {
	content := m.viewString()
	if m.showHelp {
		content = overlayHelp(content, &m.keys, m.width, m.height, m.styles)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.ReportFocus = true
	view.WindowTitle = "whatchamacallit: " + m.currentTab().Name
	return view
}

func (m *Model) setKeymap(name string) error {
	mapping, err := resolveKeymap(name)
	if err != nil {
		return err
	}
	m.keys = *mapping
	return nil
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
