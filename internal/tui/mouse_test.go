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

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

func TestViewEnablesMouse(t *testing.T) {
	m := newModel(parityData(), nil, model.Selection{}, time.Minute)
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("view does not enable mouse")
	}
}

func TestMouseWheelScrolls(t *testing.T) {
	m := tallModel(t, tallCount)
	wheel := tea.MouseWheelMsg(
		tea.Mouse{
			Button: tea.MouseWheelDown,
		},
	)
	_, _ = m.Update(wheel)
	if m.viewport.YOffset() == 0 {
		t.Fatal("wheel did not scroll")
	}
}

func TestMouseClickSwitchesTab(t *testing.T) {
	m := tallModel(t, tallCount)
	m.width = wideFooter
	m.syncViewport()
	layout := layoutTabBar(m.tabs, 0, m.width, m.styles)
	target := layout.hits[0]
	for _, hit := range layout.hits {
		if hit.index == 4 {
			target = hit
		}
	}
	click := tea.MouseClickMsg(
		tea.Mouse{
			X:      target.start,
			Y:      tabBarRow,
			Button: tea.MouseLeft,
		},
	)
	_, _ = m.Update(click)
	if m.currentTab().Name != m.tabs[4].Name {
		t.Fatalf("tab = %q", m.currentTab().Name)
	}
}

func TestMouseClickBelowBarIgnored(t *testing.T) {
	m := tallModel(t, tallCount)
	before := m.currentTab().Name
	click := tea.MouseClickMsg(
		tea.Mouse{
			X:      2,
			Y:      tabBarRow + 1,
			Button: tea.MouseLeft,
		},
	)
	_, _ = m.Update(click)
	if m.currentTab().Name != before {
		t.Fatalf("tab = %q", m.currentTab().Name)
	}
}
