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
	tea "charm.land/bubbletea/v2"
)

const (
	masterPanelTopRows    = 3
	masterTableHeaderRows = 1
)

func (m *Model) updateMaster(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = typed.Width
		m.height = typed.Height
		layout := layoutShell(m.width, m.height)
		if layout.DetailVisible {
			m.detailOverlay = false
		}
		m.ensureMasterTable(&layout)
	case tea.KeyPressMsg:
		return m.updateMasterKey(typed)
	case tea.MouseMsg:
		return m.updateMasterMouse(typed)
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
		m.rebuildMasterTable()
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
	}
	return m, nil
}

func (m *Model) updateMasterKey(typed tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	keys := &m.masterKeys
	if key.Matches(typed, keys.Quit) {
		if runner, ok := m.runningRunner(); ok {
			cmd := quitWithStopCmd(runner)
			return m, cmd
		}
		return m, tea.Quit
	}
	if key.Matches(typed, keys.Help) {
		m.showHelp = !m.showHelp
		return m, nil
	}
	if key.Matches(typed, keys.Close) {
		if m.showHelp {
			m.showHelp = false
			return m, nil
		}
		m.closeDetail()
		return m, nil
	}
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	switch {
	case key.Matches(typed, keys.Left):
		m.moveMasterTab(-1)
		cmd := m.scheduleBenchTick()
		return m, cmd
	case key.Matches(typed, keys.Right):
		m.moveMasterTab(1)
		cmd := m.scheduleBenchTick()
		return m, cmd
	case key.Matches(typed, keys.Up):
		m.masterTable.move(-1)
	case key.Matches(typed, keys.Down):
		m.masterTable.move(1)
	case key.Matches(typed, keys.PageUp):
		m.masterTable.page(-1)
	case key.Matches(typed, keys.PageDown):
		m.masterTable.page(1)
	case key.Matches(typed, keys.Top):
		m.masterTable.top()
	case key.Matches(typed, keys.Bottom):
		m.masterTable.bottom()
	case key.Matches(typed, keys.Detail):
		m.toggleDetail()
		m.ensureMasterTable(&layout)
	case key.Matches(typed, keys.Bench):
		cmd := m.toggleRunner()
		return m, cmd
	case key.Matches(typed, keys.Mode):
		m.cycleRunnerMode()
	case key.Matches(typed, keys.Test):
		cmd := m.cycleTester()
		return m, cmd
	}
	return m, nil
}

func (m *Model) updateMasterMouse(typed tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.showHelp {
		return m, nil
	}
	layout := layoutShell(m.width, m.height)
	switch mouse := typed.(type) {
	case tea.MouseWheelMsg:
		if m.detailOverlay {
			return m, nil
		}
		m.ensureMasterTable(&layout)
		if mouse.Button == tea.MouseWheelUp {
			m.masterTable.move(-1)
		} else {
			m.masterTable.move(1)
		}
	case tea.MouseClickMsg:
		if mouse.Y == layout.TabStrip.Y {
			if index := masterTabIndexAt(
				mouse.X-layout.TabStrip.X,
				m.tabs,
				m.tabIndex,
				layout.TabStrip.Width,
				m.styles,
			); index >= 0 {
				m.setMasterTab(index)
			}
			return m, nil
		}
		if m.detailOverlay {
			return m, nil
		}
		m.masterTableClick(mouse, &layout)
	}
	return m, nil
}

func (m *Model) moveMasterTab(delta int) {
	m.setMasterTab(m.tabIndex + delta)
}

func (m *Model) setMasterTab(index int) {
	if index < 0 || index >= len(m.tabs) {
		return
	}
	m.tabIndex = index
	m.detailOverlay = false
	m.rebuildMasterTable()
}

func (m *Model) masterTableClick(mouse tea.MouseClickMsg, layout *shellLayout) {
	if mouse.X < layout.Table.X || mouse.X >= layout.Table.X+layout.Table.Width {
		return
	}
	rowStart := layout.Content.Y + masterPanelTopRows + masterTableHeaderRows
	if mouse.Y < rowStart {
		return
	}
	m.ensureMasterTable(layout)
	if m.masterTable == nil {
		return
	}
	if index := m.masterTable.rowAt(mouse.Y - rowStart); index >= 0 {
		m.masterTable.table.SetCursor(index)
		m.masterTable.syncStart()
	}
}
