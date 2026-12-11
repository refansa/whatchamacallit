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
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

func masterFixtureModel() *Model {
	m := newModel(parityData(), nil, model.Selection{}, time.Minute)
	m.width = 100
	m.height = 40
	m.SetTab("CPU")
	return m
}

func TestMasterDetailViewWide(t *testing.T) {
	m := masterFixtureModel()
	got := m.masterDetailView()
	lines := strings.Split(got, "\n")
	if len(lines) != 40 {
		t.Fatalf("lines = %d", len(lines))
	}
	for index, line := range lines {
		if width := styleWidth(line); width != 100 {
			t.Fatalf("line %d width = %d", index, width)
		}
	}
	required := []string{
		"whatchamacallit",
		"CPU",
		"Field",
		"Value",
		"Detail",
		"Vendor",
		"GenuineIntel",
		"CPUID 0x0",
	}
	for _, want := range required {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if !strings.Contains(got, "detail") {
		t.Fatal("footer detail hint missing")
	}
}

func TestMasterViewIntegration(t *testing.T) {
	m := masterFixtureModel()
	view := m.View()
	if !view.AltScreen || !view.ReportFocus {
		t.Fatal("view integration flags missing")
	}
	if view.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("mouse mode missing")
	}
	if view.WindowTitle != "whatchamacallit: CPU" {
		t.Fatalf("title = %q", view.WindowTitle)
	}
	if !strings.Contains(view.Content, "Detail") {
		t.Fatal("master view not used")
	}
}

func TestMasterDetailViewEveryTab(t *testing.T) {
	m := masterFixtureModel()
	for _, tab := range m.tabs {
		m.SetTab(tab.Name)
		got := m.masterDetailView()
		lines := strings.Split(got, "\n")
		if len(lines) != 40 {
			t.Fatalf("%s lines = %d", tab.Name, len(lines))
		}
		for index, line := range lines {
			if width := styleWidth(line); width != 100 {
				t.Fatalf("%s line %d width = %d", tab.Name, index, width)
			}
		}
		if !strings.Contains(got, tab.Name) {
			t.Fatalf("%s missing tab title", tab.Name)
		}
	}
}

func TestMasterDetailViewNarrow(t *testing.T) {
	m := masterFixtureModel()
	m.width = 40
	m.height = 16
	m.detailOverlay = false
	closed := m.masterDetailView()
	if strings.Contains(closed, "Detail") {
		t.Fatal("detail visible before enter")
	}
	if lines := strings.Split(closed, "\n"); len(lines) != 16 {
		t.Fatalf("closed lines = %d", len(lines))
	}
	m.detailOverlay = true
	open := m.masterDetailView()
	if !strings.Contains(open, "Detail") {
		t.Fatal("detail overlay missing")
	}
	if !strings.Contains(open, "GenuineIntel") {
		t.Fatal("detail value missing")
	}
	for index, line := range strings.Split(open, "\n") {
		if width := styleWidth(line); width > 40 {
			t.Fatalf("overlay line %d width = %d", index, width)
		}
	}
}

func TestToggleAndCloseDetail(t *testing.T) {
	m := masterFixtureModel()
	m.toggleDetail()
	if m.detailVisible {
		t.Fatal("wide detail did not hide")
	}
	m.toggleDetail()
	if !m.detailVisible {
		t.Fatal("wide detail did not show")
	}
	m.width = 40
	m.height = 16
	m.toggleDetail()
	if !m.detailOverlay {
		t.Fatal("narrow detail did not open")
	}
	if !m.closeDetail() {
		t.Fatal("closeDetail returned false")
	}
	if m.detailOverlay {
		t.Fatal("narrow detail did not close")
	}
	if m.closeDetail() {
		t.Fatal("closeDetail closed an already closed overlay")
	}
}

func TestMasterDetailViewHiddenPane(t *testing.T) {
	m := masterFixtureModel()
	m.detailVisible = false
	got := m.masterDetailView()
	if strings.Contains(got, "Detail") {
		t.Fatal("detail pane rendered while hidden")
	}
	if lines := strings.Split(got, "\n"); len(lines) != 40 {
		t.Fatalf("lines = %d", len(lines))
	}
}
