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
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestMasterUpdateTab(t *testing.T) {
	m := masterFixtureModel()
	_, _ = m.Update(namedKey(tea.KeyRight))
	if m.currentTab().Name != "Caches" {
		t.Fatalf("tab = %q", m.currentTab().Name)
	}
	if m.masterTable == nil || m.masterTab != "Caches" {
		t.Fatalf("master table = %+v tab=%q", m.masterTable, m.masterTab)
	}
}

func TestMasterEnterDetail(t *testing.T) {
	m := masterFixtureModel()
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if m.detailVisible {
		t.Fatal("wide detail did not hide")
	}
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if !m.detailVisible {
		t.Fatal("wide detail did not show")
	}
	m.width = 40
	m.height = 16
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if !m.detailOverlay {
		t.Fatal("narrow overlay did not open")
	}
	_, _ = m.Update(namedKey(tea.KeyEsc))
	if m.detailOverlay {
		t.Fatal("narrow overlay did not close")
	}
}

func TestMasterHelpEsc(t *testing.T) {
	m := masterFixtureModel()
	_, _ = m.Update(runeKey('?'))
	if !m.showHelp {
		t.Fatal("help did not open")
	}
	_, cmd := m.Update(namedKey(tea.KeyEsc))
	if cmd != nil {
		t.Fatal("esc returned a command")
	}
	if m.showHelp {
		t.Fatal("help did not close")
	}
}

func TestMasterBenchKey(t *testing.T) {
	runner := &fakeRunner{
		name: "bench",
	}
	m := benchModel(t, runner)
	_, cmd := m.Update(runeKey('b'))
	if runner.starts != 1 {
		t.Fatalf("starts = %d", runner.starts)
	}
	if cmd == nil {
		t.Fatal("bench command missing")
	}
}

func TestMasterEnterDoesNotStartBench(t *testing.T) {
	runner := &fakeRunner{
		name: "bench",
	}
	m := benchModel(t, runner)
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if runner.starts != 0 {
		t.Fatalf("starts = %d", runner.starts)
	}
}

func TestMasterCacheKey(t *testing.T) {
	tester := &fakeTester{
		name:   "caches",
		result: true,
	}
	m := cacheModel(t, tester)
	_, _ = m.Update(runeKey('t'))
	if tester.calls != 1 {
		t.Fatalf("calls = %d", tester.calls)
	}
}

func TestMasterRefreshKeepsSelection(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	m.masterTable.move(1)
	key := m.masterTable.selectedKey()
	m.rebuildMasterTable()
	if got := m.masterTable.selectedKey(); got != key {
		t.Fatalf("key = %q want %q", got, key)
	}
}

func TestMasterCollectedKeepsSelection(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	m.masterTable.move(1)
	key := m.masterTable.selectedKey()
	m.request = 1
	msg := collectedMsg{
		data: parityData(),
		tab:  "CPU",
		id:   1,
	}
	_, _ = m.Update(msg)
	if got := m.masterTable.selectedKey(); got != key {
		t.Fatalf("key = %q want %q", got, key)
	}
}

func TestMasterTabClick(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	hit := layoutMasterTabs(m.tabs, m.tabIndex, layout.TabStrip.Width, m.styles).hits[4]
	click := tea.MouseClickMsg{
		X:      layout.TabStrip.X + hit.start,
		Y:      layout.TabStrip.Y,
		Button: tea.MouseLeft,
	}
	_, _ = m.Update(click)
	if m.currentTab().Name != m.tabs[4].Name {
		t.Fatalf("tab = %q", m.currentTab().Name)
	}
}

func TestMasterTableClick(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	click := tea.MouseClickMsg{
		X:      layout.Table.X + 1,
		Y:      layout.Content.Y + masterPanelTopRows + masterTableHeaderRows,
		Button: tea.MouseLeft,
	}
	_, _ = m.Update(click)
	if m.masterTable.selectedRef() == nil {
		t.Fatal("no field selected")
	}
}

func TestMasterTableClickSecondRow(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	click := tea.MouseClickMsg{
		X:      layout.Table.X + 1,
		Y:      layout.Content.Y + masterPanelTopRows + masterTableHeaderRows + 2,
		Button: tea.MouseLeft,
	}
	_, _ = m.Update(click)
	selected := m.masterTable.selectedRef()
	if selected == nil || selected.Label != "Cores" {
		t.Fatalf("selected = %+v", selected)
	}
}

func TestMasterWheelMoves(t *testing.T) {
	m := masterFixtureModel()
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	before := m.masterTable.selectedKey()
	wheel := tea.MouseWheelMsg{
		X:      layout.Table.X + 1,
		Y:      layout.Content.Y + masterPanelTopRows,
		Button: tea.MouseWheelDown,
	}
	_, _ = m.Update(wheel)
	if got := m.masterTable.selectedKey(); got == before {
		t.Fatalf("selection did not move from %q", before)
	}
}

func TestMasterFocusPause(t *testing.T) {
	m := masterFixtureModel()
	m.focused = false
	_, cmd := m.Update(refreshMsg{})
	if cmd != nil {
		t.Fatal("blurred refresh returned a command")
	}
	m.focused = true
	_, cmd = m.Update(refreshMsg{})
	if cmd == nil {
		t.Fatal("focused refresh returned no command")
	}
}

func TestMasterQuitStopsRunner(t *testing.T) {
	runner := &fakeRunner{
		name:    "bench",
		running: true,
	}
	m := benchModel(t, runner)
	_, cmd := m.Update(runeKey('q'))
	if cmd == nil {
		t.Fatal("quit command missing")
	}
	_ = cmd()
	if runner.stops != 1 {
		t.Fatalf("stops = %d", runner.stops)
	}
}
