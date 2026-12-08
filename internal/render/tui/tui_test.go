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
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

func fixture() *model.Data {
	data := &model.Data{}

	processor := data.Tab("CPU").Frame("Processor")
	processor.Set("Vendor", model.Known("GenuineIntel"))
	data.Tab("CPU").Frames = append(data.Tab("CPU").Frames,
		model.CPUTypeFrame(0, "P-core", []model.Label{
			{
				Name:  "Cores",
				Value: model.Known("8"),
			},
		}))

	cache := data.Tab("Caches").Frame("L1 Cache")
	cache.Set("Size", model.Known("32 KB"))

	data.Tab("Memory").Frames = []model.Frame{
		model.DIMMFrame(0, []model.Label{
			{
				Name:  "Size",
				Value: model.Known("8 GB"),
			},
		}),
		model.DIMMFrame(1, []model.Label{
			{
				Name:  "Size",
				Value: model.Known("16 GB"),
			},
		}),
	}

	data.Tab("Graphics").Frames = []model.Frame{
		model.CardFrame(0, []model.Label{
			{
				Name:  "Model",
				Value: model.Known("Card A"),
			},
		}),
		model.CardFrame(1, []model.Label{
			{
				Name:  "Model",
				Value: model.Known("Card B"),
			},
		}),
	}

	system := data.Tab("System").Frame("System")
	system.Set("Operating System Platform", model.Known("linux"))
	system.Set("UEFI Boot", model.KnownFlag(true))
	return data
}

func newUI(t *testing.T, keymapName string) (*UI, tcell.SimulationScreen) {
	t.Helper()

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(100, 40)

	ui, err := New(fixture(), screen, nil, keymapName, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return ui, screen
}

func screenText(screen tcell.SimulationScreen) string {
	cells, width, height := screen.GetContents()
	var b strings.Builder
	for y := range height {
		for x := range width {
			b.WriteString(string(cells[y*width+x].Runes))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func rightEvent(keymapName string) *tcell.EventKey {
	switch keymapName {
	case "arrows":
		return tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)
	case "emacs":
		return tcell.NewEventKey(tcell.KeyCtrlF, 0, tcell.ModNone)
	default:
		return tcell.NewEventKey(tcell.KeyRune, 'l', tcell.ModNone)
	}
}

func TestUnknownKeymap(t *testing.T) {
	if _, err := New(fixture(), nil, nil, "bogus", time.Second); !errors.Is(err, ErrKeymap) {
		t.Fatalf("err = %v, want ErrKeymap", err)
	}
}

func TestEveryTabReachableByKeymap(t *testing.T) {
	want := []string{
		"CPU",
		"Caches",
		"Motherboard",
		"Memory",
		"System",
		"Graphics",
		"Bench",
		"About",
	}
	for _, keymapName := range []string{
		"arrows",
		"emacs",
		"inverted-t",
		"vim",
	} {
		ui, _ := newUI(t, keymapName)
		for index, name := range want {
			if ui.currentTab().Name != name {
				t.Fatalf("%s: tab %d = %q, want %q", keymapName, index, ui.currentTab().Name, name)
			}
			ui.handleKey(rightEvent(keymapName))
		}
	}
}

func TestPaneCarriesEveryLabel(t *testing.T) {
	ui, screen := newUI(t, "arrows")
	for index, tab := range ui.tabs {
		ui.tabIndex = index
		ui.draw()
		text := screenText(screen)
		for _, frame := range tab.Frames {
			if !render.SelectedFrame(frame, ui.selection) {
				continue
			}
			if !strings.Contains(text, frame.Name) {
				t.Errorf("%s pane missing frame %q", tab.Name, frame.Name)
			}
			for _, label := range frame.Labels {
				if !strings.Contains(text, label.Name) {
					t.Errorf("%s pane missing label %q", tab.Name, label.Name)
				}
			}
		}
	}
}

func TestSelectionSkipsUnselectedFrames(t *testing.T) {
	ui, screen := newUI(t, "arrows")
	ui.tabIndex = 3

	ui.draw()
	if !strings.Contains(screenText(screen), "Stick 0") {
		t.Fatalf("first stick missing")
	}
	if strings.Contains(screenText(screen), "Stick 1") {
		t.Fatalf("second stick rendered without selection")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone))
	if ui.Selection().Stick != 1 {
		t.Fatalf("stick = %d, want 1", ui.Selection().Stick)
	}
	ui.draw()
	if !strings.Contains(screenText(screen), "Stick 1") {
		t.Fatalf("selected stick missing")
	}
	if strings.Contains(screenText(screen), "Stick 0") {
		t.Fatalf("previous stick still rendered")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if ui.Selection().Stick != 0 {
		t.Fatalf("stick = %d, want 0", ui.Selection().Stick)
	}
}

func TestHelpToggles(t *testing.T) {
	ui, screen := newUI(t, "arrows")
	ui.tabIndex = 4
	ui.draw()
	if strings.Contains(screenText(screen), "Toggle help") {
		t.Fatal("help panel drawn before opening")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 'h', tcell.ModNone))
	if !ui.help {
		t.Fatal("help did not open")
	}
	ui.draw()
	withHelp := screenText(screen)
	if !strings.Contains(withHelp, "Toggle help") || !strings.Contains(withHelp, "Help") {
		t.Fatal("help panel missing")
	}
	if !strings.Contains(withHelp, "Operating System Platform") {
		t.Fatal("help panel replaced the pane instead of overlaying it")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 'h', tcell.ModNone))
	if ui.help {
		t.Fatal("help did not close")
	}
	ui.draw()
	if strings.Contains(screenText(screen), "Toggle help") {
		t.Fatal("help panel still drawn")
	}
}

func TestQuitKeys(t *testing.T) {
	for _, event := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone),
	} {
		ui, _ := newUI(t, "arrows")
		if !ui.handleKey(event) {
			t.Errorf("key %v did not quit", event.Key())
		}
	}
}

type countingCollector struct {
	name  string
	calls int
}

func (c *countingCollector) Name() string {
	return c.name
}

func (c *countingCollector) Fill(context.Context, *model.Data) error {
	c.calls++
	return nil
}

func TestRefreshOnlyRunsVisibleTabCollectors(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	system := &countingCollector{
		name: "system",
	}
	user := &countingCollector{
		name: "user",
	}
	ui, err := New(fixture(), screen, []model.Collector{
		system,
		user,
	}, "arrows", time.Second)
	if err != nil {
		t.Fatal(err)
	}

	ui.tabIndex = 0
	ui.refreshVisible(context.Background())
	if system.calls != 0 || user.calls != 0 {
		t.Fatalf("collectors ran on the CPU tab: %d, %d", system.calls, user.calls)
	}

	ui.tabIndex = 4
	ui.refreshVisible(context.Background())
	if system.calls != 1 || user.calls != 0 {
		t.Fatalf("collectors = %d, %d", system.calls, user.calls)
	}
}

func TestFrameBordersAlign(t *testing.T) {
	for _, width := range []int{
		100,
		40,
	} {
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		screen.SetSize(width, 30)
		ui, err := New(fixture(), screen, nil, "arrows", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		ui.tabIndex = 4
		ui.draw()

		cells, screenWidth, height := screen.GetContents()
		rows := make([]string, 0, height)
		for y := range height {
			var b strings.Builder
			for x := range screenWidth {
				b.WriteString(string(cells[y*screenWidth+x].Runes))
			}
			rows = append(rows, strings.TrimRight(b.String(), " "))
		}

		topWidth := -1
		for _, row := range rows {
			box := strings.TrimLeft(row, " ")
			switch {
			case strings.HasPrefix(box, "┌"):
				topWidth = utf8.RuneCountInString(box)
			case strings.HasPrefix(box, "│"):
				if got := utf8.RuneCountInString(box); got != topWidth {
					t.Fatalf("width %d: row width %d, top width %d: %q", width, got, topWidth, box)
				}
			case strings.HasPrefix(box, "└"):
				if got := utf8.RuneCountInString(box); got != topWidth {
					t.Fatalf("width %d: bottom width %d, top width %d", width, got, topWidth)
				}
			}
		}
		if topWidth < 0 {
			t.Fatalf("width %d: no frame drawn", width)
		}
	}
}
