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
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	testWidth  = 100
	testHeight = 40
)

func modelData() *model.Data {
	data := &model.Data{}
	data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("Vendor A"))
	return data
}

func TestModelWindowSize(t *testing.T) {
	m := newModel(modelData(), nil, model.Selection{}, time.Second)
	size := tea.WindowSizeMsg{}
	size.Width = testWidth
	size.Height = testHeight
	_, _ = m.Update(size)
	if m.width != testWidth {
		t.Fatalf("width = %d", m.width)
	}
	if m.height != testHeight {
		t.Fatalf("height = %d", m.height)
	}
	if m.viewport.Height() != testHeight-chromeRows {
		t.Fatalf("viewport height = %d", m.viewport.Height())
	}
}

func TestModelQuitKeys(t *testing.T) {
	messages := []tea.KeyPressMsg{
		tea.KeyPressMsg(
			tea.Key{
				Text: quitKey,
				Code: 'q',
			},
		),
		tea.KeyPressMsg(
			tea.Key{
				Code: tea.KeyEscape,
			},
		),
		tea.KeyPressMsg(
			tea.Key{
				Code: 'c',
				Mod:  tea.ModCtrl,
			},
		),
	}
	for _, message := range messages {
		m := newModel(modelData(), nil, model.Selection{}, time.Second)
		_, cmd := m.Update(message)
		if cmd == nil {
			t.Fatalf("%q did not quit", message.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%q returned %T", message.String(), cmd())
		}
	}
}

func TestModelView(t *testing.T) {
	m := newModel(modelData(), nil, model.Selection{}, time.Second)
	view := m.View()
	if !view.AltScreen {
		t.Fatal("view is not alternate screen")
	}
	if !strings.Contains(view.Content, "CPU") {
		t.Fatalf("view content = %q", view.Content)
	}
}

func TestNewModelStoresCollectors(t *testing.T) {
	collector := &recordingCollector{}
	collector.name = "cpu"
	collectors := []model.Collector{
		collector,
	}
	selection := model.Selection{}
	selection.Stick = 1
	m := newModel(modelData(), collectors, selection, time.Minute)
	if len(m.collectors) != 1 {
		t.Fatalf("collectors = %d", len(m.collectors))
	}
}

func TestNewValidatesKeymap(t *testing.T) {
	if _, err := New(modelData(), nil, model.Selection{}, "bogus", time.Second); !errors.Is(err, ErrKeymap) {
		t.Fatalf("err = %v", err)
	}
}

func TestNewSetsKeymapAndTab(t *testing.T) {
	collector := &recordingCollector{}
	collector.name = "cpu"
	collectors := []model.Collector{
		collector,
	}
	selection := model.Selection{}
	selection.Core = 1
	m, err := New(modelData(), collectors, selection, keymapVim, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	m.SetTab("CPU")
	if got := m.keys.Left.Keys()[0]; got != "h" {
		t.Fatalf("left key = %q", got)
	}
	if !strings.Contains(m.View().Content, "CPU") {
		t.Fatal("view missing the active tab")
	}
}

func TestFocusPausesRefresh(t *testing.T) {
	m := newModel(modelData(), nil, model.Selection{}, time.Second)
	_, _ = m.Update(tea.BlurMsg{})
	if m.focused {
		t.Fatal("blur did not clear focus")
	}
	if _, cmd := m.Update(refreshMsg{}); cmd != nil {
		t.Fatal("blurred model rescheduled a refresh")
	}
	_, cmd := m.Update(tea.FocusMsg{})
	if cmd == nil {
		t.Fatal("focus did not resume refresh")
	}
	if !m.focused {
		t.Fatal("focus was not restored")
	}
}

func TestViewTitleAndFocusReporting(t *testing.T) {
	m := newModel(modelData(), nil, model.Selection{}, time.Second)
	view := m.View()
	if view.WindowTitle != "whatchamacallit: CPU" {
		t.Fatalf("title = %q", view.WindowTitle)
	}
	if !view.ReportFocus {
		t.Fatal("focus reporting is off")
	}
}
