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
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

func refreshModel(t *testing.T, collectors []model.Collector) *Model {
	t.Helper()
	data := &model.Data{}
	data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("A"))
	data.Tab("Memory").Frame("Memory").Set("Size", model.Known("8 GB"))
	m := newModel(data, collectors, model.Selection{}, time.Second)
	m.width = wideFooter
	m.height = testHeight
	m.syncViewport()
	return m
}

func TestRefreshOnlyRunsActiveTab(t *testing.T) {
	cpu := &recordingCollector{}
	cpu.name = "cpu"
	cpu.fill = func(data *model.Data) {
		data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("B"))
	}
	system := &recordingCollector{}
	system.name = "system"
	m := refreshModel(t, []model.Collector{
		cpu,
		system,
	})
	m.setTab("CPU")
	cmd := m.collectActive()
	if cmd == nil {
		t.Fatal("no command for the active tab")
	}
	message := cmd()
	_, _ = m.Update(message)
	if cpu.calls != 1 {
		t.Fatalf("cpu calls = %d", cpu.calls)
	}
	if system.calls != 0 {
		t.Fatalf("system calls = %d", system.calls)
	}
	value, _ := labelValue(m.data.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "B" {
		t.Fatalf("vendor = %q", value)
	}
}

func TestStaleCollectedDiscarded(t *testing.T) {
	cpu := &recordingCollector{}
	cpu.name = "cpu"
	cpu.fill = func(data *model.Data) {
		data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("B"))
	}
	m := refreshModel(t, []model.Collector{
		cpu,
	})
	m.setTab("CPU")
	message := m.collectActive()()
	m.setTab("Memory")
	_, _ = m.Update(message)
	value, _ := labelValue(m.data.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "A" {
		t.Fatalf("stale result replaced data: %q", value)
	}
}

func TestCollectedRecomputesTabs(t *testing.T) {
	cpu := &recordingCollector{}
	cpu.name = "cpu"
	cpu.fill = func(data *model.Data) {
		data.Tab("User").Frame("User").Set("Username", model.Known("user"))
	}
	m := refreshModel(t, []model.Collector{
		cpu,
	})
	m.setTab("CPU")
	message := m.collectActive()()
	_, _ = m.Update(message)
	found := false
	for _, tab := range m.tabs {
		if tab.Name == "User" {
			found = true
		}
	}
	if !found {
		t.Fatal("User tab missing after collection")
	}
}

func TestHiddenActiveTabClamps(t *testing.T) {
	m := refreshModel(t, nil)
	m.tabIndex = len(m.tabs) - 1
	m.data.Tab("Graphics").Hidden = true
	m.reconcileTabs()
	if m.tabIndex >= len(m.tabs) {
		t.Fatalf("tab index = %d, tabs = %d", m.tabIndex, len(m.tabs))
	}
}

func TestRefreshScheduling(t *testing.T) {
	m := refreshModel(t, nil)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init did not schedule a refresh")
	}
	_, cmd := m.Update(refreshMsg{})
	if cmd == nil {
		t.Fatal("refresh message did not reschedule")
	}
}

func TestNewerRequestDiscardsOlder(t *testing.T) {
	m := refreshModel(t, nil)
	m.setTab("CPU")
	older := &model.Data{}
	older.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("old"))
	m.request = 1
	message := collectedMsg{
		data: older,
		tab:  tabCPU,
		id:   1,
	}
	m.request = 2
	m.applyCollected(message)
	value, _ := labelValue(m.data.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "A" {
		t.Fatalf("older result applied: %q", value)
	}
	message.id = 2
	m.applyCollected(message)
	value, _ = labelValue(m.data.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "old" {
		t.Fatalf("newer result ignored: %q", value)
	}
}
