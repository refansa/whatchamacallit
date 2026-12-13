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

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

func TestMasterEveryLabelReachable(t *testing.T) {
	m := masterFixtureModel()
	for _, tab := range m.tabs {
		m.SetTab(tab.Name)
		layout := layoutShell(m.width, m.height)
		m.ensureMasterTable(&layout)
		present := make(map[fieldRef]bool, len(m.masterTable.refs))
		for _, reference := range m.masterTable.refs {
			if reference != nil {
				present[*reference] = true
			}
		}
		for _, frame := range tab.Frames {
			if !render.SelectedFrame(frame, m.selection) {
				continue
			}
			for _, label := range frame.Labels {
				reference := fieldRef{
					Tab:     tab.Name,
					Section: frame.Name,
					Label:   label.Name,
				}
				if !present[reference] {
					t.Fatalf("%s missing %+v", tab.Name, reference)
				}
			}
		}
	}
}

func TestMasterValueStates(t *testing.T) {
	data := &model.Data{}
	frame := data.Tab("CPU").Frame("Processor")
	frame.Set("Known", model.Known("yes"))
	frame.Set("Unknown", model.Unknown("read failed"))
	frame.Set("Unavailable", model.Unavailable("not supported"))
	m := newModel(data, nil, model.Selection{}, time.Minute)
	m.width = 100
	m.height = 40
	m.SetTab("CPU")
	layout := layoutShell(m.width, m.height)
	m.ensureMasterTable(&layout)
	if got := m.masterDetailView(); !strings.Contains(got, "known") {
		t.Fatal("known state missing")
	}
	m.masterTable.move(1)
	if got := m.masterDetailView(); !strings.Contains(got, "unknown") {
		t.Fatal("unknown state missing")
	}
	if got := m.masterDetailView(); !strings.Contains(got, "read failed") {
		t.Fatal("unknown detail missing")
	}
	m.masterTable.move(1)
	if got := m.masterDetailView(); !strings.Contains(got, "unavailable") {
		t.Fatal("unavailable state missing")
	}
	if got := m.masterDetailView(); !strings.Contains(got, "not supported") {
		t.Fatal("unavailable detail missing")
	}
}

func TestMasterBreakpointView(t *testing.T) {
	m := masterFixtureModel()
	m.width = 94
	wide := m.masterDetailView()
	if !strings.Contains(wide, "Detail") {
		t.Fatal("detail missing at 94 columns")
	}
	m.width = 93
	narrow := m.masterDetailView()
	if strings.Contains(narrow, "Detail") {
		t.Fatal("detail present at 93 columns")
	}
}
