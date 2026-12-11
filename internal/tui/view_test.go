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
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

const (
	tallWidth  = 40
	tallHeight = 16
	tallCount  = 10
)

func tallData(count int) *model.Data {
	data := &model.Data{}
	for index := range count {
		frame := data.Tab("CPU").Frame(fmt.Sprintf("Frame %d", index))
		frame.Set("Value", model.Known(fmt.Sprintf("Value %d", index)))
	}
	data.Tab("Memory").Frame("Memory").Set("Size", model.Known("8 GB"))
	return data
}

func tallModel(t *testing.T, count int) *Model {
	t.Helper()
	m := newModel(tallData(count), nil, model.Selection{}, time.Second)
	m.width = tallWidth
	m.height = tallHeight
	m.syncViewport()
	return m
}

func TestScrollRevealsFrames(t *testing.T) {
	m := tallModel(t, tallCount)
	content := m.viewString()
	if !strings.Contains(content, "Frame 0") {
		t.Fatal("first frame missing")
	}
	if strings.Contains(content, fmt.Sprintf("Frame %d", tallCount-1)) {
		t.Fatal("last frame visible before scrolling")
	}
	_, _ = m.Update(namedKey(tea.KeyDown))
	if m.viewport.YOffset() == 0 {
		t.Fatal("scroll down did nothing")
	}
	_, _ = m.Update(namedKey(tea.KeyEnd))
	if !m.viewport.AtBottom() {
		t.Fatal("End did not reach the bottom")
	}
	if !strings.Contains(m.viewString(), fmt.Sprintf("Frame %d", tallCount-1)) {
		t.Fatal("last frame missing at the bottom")
	}
	_, _ = m.Update(namedKey(tea.KeyHome))
	if m.viewport.YOffset() != 0 {
		t.Fatalf("Home left offset %d", m.viewport.YOffset())
	}
}

func TestTabSwitchResetsScroll(t *testing.T) {
	m := tallModel(t, tallCount)
	_, _ = m.Update(namedKey(tea.KeyEnd))
	if m.viewport.YOffset() == 0 {
		t.Fatal("scroll did not move")
	}
	m.setTab("Memory")
	if m.viewport.YOffset() != 0 {
		t.Fatalf("offset after tab switch = %d", m.viewport.YOffset())
	}
}

func TestViewKeepsChrome(t *testing.T) {
	m := tallModel(t, tallCount)
	_, _ = m.Update(namedKey(tea.KeyEnd))
	lines := strings.Split(m.viewString(), "\n")
	if len(lines) != tallHeight {
		t.Fatalf("lines = %d", len(lines))
	}
	if !strings.Contains(lines[0], "CPU") {
		t.Fatal("tab bar overwritten")
	}
	if got := strings.Count(lines[1], "─"); got != tallWidth {
		t.Fatalf("separator cells = %d", got)
	}
	if !strings.Contains(lines[len(lines)-1], "type") {
		t.Fatal("footer overwritten")
	}
}

func TestContentHonorsSelection(t *testing.T) {
	data := &model.Data{}
	first := model.DIMMFrame(0, nil)
	first.Set("Size", model.Known("8 GB"))
	second := model.DIMMFrame(1, nil)
	second.Set("Size", model.Known("16 GB"))
	data.Tab("Memory").Frames = append(
		data.Tab("Memory").Frames,
		first,
		second,
	)
	selection := model.Selection{}
	selection.Stick = 1
	m := newModel(data, nil, selection, time.Second)
	m.width = tallWidth
	m.height = tallHeight
	m.setTab("Memory")
	m.syncViewport()
	content := m.contentString()
	if !strings.Contains(content, "Stick 1") {
		t.Fatal("selected stick missing")
	}
	if strings.Contains(content, "Stick 0") {
		t.Fatal("unselected stick rendered")
	}
}

func TestPaneCarriesEveryLabel(t *testing.T) {
	m := newModel(parityData(), nil, model.Selection{}, time.Minute)
	m.width = wideFooter
	m.height = testHeight
	for index, tab := range m.tabs {
		m.tabIndex = index
		m.syncViewport()
		content := m.contentString()
		for _, frame := range tab.Frames {
			if !render.SelectedFrame(frame, m.selection) {
				continue
			}
			if !strings.Contains(content, frame.Name) {
				t.Errorf("%s missing frame %q", tab.Name, frame.Name)
			}
			for _, label := range frame.Labels {
				if !strings.Contains(content, label.Name) {
					t.Errorf("%s missing label %q", tab.Name, label.Name)
				}
			}
		}
	}
}
