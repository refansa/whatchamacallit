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
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/pkg/bench"
	"github.com/refansa/whatchamacallit/pkg/cache"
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

func benchUI(t *testing.T) (*UI, tcell.SimulationScreen, collect.Bench) {
	t.Helper()

	controller := bench.NewController(bench.Fast, 2, time.Minute)
	collector := collect.NewBenchWithController(controller)
	t.Cleanup(collector.Stop)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(100, 40)

	ui, err := New(fixture(), screen, []model.Collector{
		collector,
	}, "arrows", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ui.SetTab("Bench")
	return ui, screen, collector
}

func enterEvent() *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
}

func TestRegisteredCollectorsMapToTabs(t *testing.T) {
	cfg := config.Default()
	for _, collector := range collect.All(&cfg) {
		if collectorTab(collector.Name()) == "" {
			t.Errorf("collector %q has no tab mapping", collector.Name())
		}
	}
}

func cachesUI(t *testing.T) (*UI, tcell.SimulationScreen, collect.Caches) {
	t.Helper()

	collector := collect.NewCaches()
	collector.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
		}, nil
	}
	collector.Bench = func(levels []cache.Level, test cache.Test) ([]float64, error) {
		return []float64{
			1000,
		}, nil
	}

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(100, 40)

	ui, err := New(fixture(), screen, []model.Collector{
		collector,
	}, "arrows", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ui.SetTab("Caches")
	return ui, screen, collector
}

func selectedTest(t *testing.T, ui *UI) string {
	t.Helper()
	value, ok := labelValueInFrame(ui.data.Tab("Caches").Frame("Test"), "Selected")
	if !ok {
		t.Fatal("Selected label missing")
	}
	return value
}

func labelValueInFrame(frame *model.Frame, name string) (string, bool) {
	for _, label := range frame.Labels {
		if label.Name == name {
			return label.Value.Text, true
		}
	}
	return "", false
}

func TestCacheTestCyclesWithKey(t *testing.T) {
	ui, _, _ := cachesUI(t)
	ui.refreshVisible(context.Background())
	before := selectedTest(t, ui)

	ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 't', tcell.ModNone))
	ui.refreshVisible(context.Background())
	after := selectedTest(t, ui)

	if before == after {
		t.Fatalf("test selection did not change: %q", before)
	}
}

func TestBenchToggleRunsTheBenchmark(t *testing.T) {
	ui, screen, collector := benchUI(t)
	ui.refreshVisible(context.Background())
	ui.draw()
	if !strings.Contains(screenText(screen), "Inactive") {
		t.Fatalf("bench should start inactive")
	}

	ui.handleKey(enterEvent())
	if !collector.Running() {
		t.Fatal("bench did not start")
	}
	ui.refreshVisible(context.Background())
	ui.draw()
	if !strings.Contains(screenText(screen), "Active") {
		t.Fatal("running state did not reach the pane")
	}

	ui.handleKey(enterEvent())
	if collector.Running() {
		t.Fatal("bench did not stop")
	}
	ui.refreshVisible(context.Background())
	ui.draw()
	if !strings.Contains(screenText(screen), "Inactive") {
		t.Fatal("stopped state did not reach the pane")
	}
}

func TestBenchModeCyclesWithKey(t *testing.T) {
	ui, screen, collector := benchUI(t)
	ui.refreshVisible(context.Background())
	ui.draw()
	if !strings.Contains(screenText(screen), "Fast") {
		t.Fatalf("bench should start fast")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 'm', tcell.ModNone))
	if collector.Controller.Mode() != bench.Slow {
		t.Fatalf("mode = %v, want Slow", collector.Controller.Mode())
	}
	ui.refreshVisible(context.Background())
	ui.draw()
	if !strings.Contains(screenText(screen), "Slow") {
		t.Fatal("slow mode did not reach the pane")
	}

	ui.handleKey(enterEvent())
	if !collector.Running() {
		t.Fatal("bench did not start")
	}
	ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 'm', tcell.ModNone))
	if collector.Controller.Mode() != bench.Slow {
		t.Error("mode changed during a run")
	}
}

func TestBenchToggleIgnoredOnOtherTabs(t *testing.T) {
	ui, _, collector := benchUI(t)
	ui.SetTab("CPU")

	ui.handleKey(enterEvent())
	if collector.Running() {
		t.Fatal("bench started from another tab")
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

	ui.SetSelection(model.Selection{
		Stick: 1,
	})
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

func TestCollectorTab(t *testing.T) {
	cases := map[string]string{
		"system":      "System",
		"user":        "User",
		"cpu":         "CPU",
		"caches":      "Caches",
		"motherboard": "Motherboard",
		"memory":      "Memory",
		"about":       "About",
		"unknown":     "",
	}
	for name, want := range cases {
		if got := collectorTab(name); got != want {
			t.Errorf("collectorTab(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRefreshVisibleRunsOnlyCurrentTab(t *testing.T) {
	cpu := &countingCollector{
		name: "cpu",
	}
	caches := &countingCollector{
		name: "caches",
	}
	ui := &UI{
		data: &model.Data{},
		collectors: []model.Collector{
			cpu,
			caches,
		},
		tabs: []model.Tab{
			{
				Name: "CPU",
			},
			{
				Name: "Caches",
			},
		},
	}
	ui.refreshVisible(context.Background())
	if cpu.calls != 1 {
		t.Errorf("cpu count = %d", cpu.calls)
	}
	if caches.calls != 0 {
		t.Errorf("caches count = %d", caches.calls)
	}
	ui.tabIndex = 1
	ui.refreshVisible(context.Background())
	if cpu.calls != 1 {
		t.Errorf("cpu count after switch = %d", cpu.calls)
	}
	if caches.calls != 1 {
		t.Errorf("caches count after switch = %d", caches.calls)
	}
}

func tallData(count int) *model.Data {
	data := &model.Data{}
	for index := range count {
		frame := data.Tab("CPU").Frame(fmt.Sprintf("Frame %d", index))
		frame.Set("Value", model.Known(fmt.Sprintf("Value %d", index)))
	}
	return data
}

func newTallUI(t *testing.T, width, height, count int) (*UI, tcell.SimulationScreen) {
	t.Helper()

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(width, height)

	ui, err := New(tallData(count), screen, nil, "arrows", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return ui, screen
}

func TestScrollRevealsHiddenFrames(t *testing.T) {
	ui, screen := newTallUI(t, 40, 16, 10)
	ui.draw()
	text := screenText(screen)
	if !strings.Contains(text, "Frame 0") {
		t.Fatal("first frame missing at offset zero")
	}
	if strings.Contains(text, "Frame 9") {
		t.Fatal("last frame visible before scrolling")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if ui.scroll == 0 {
		t.Fatal("scroll down did nothing")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone))
	if ui.scroll != ui.maxScroll() {
		t.Fatalf("scroll = %d, want %d", ui.scroll, ui.maxScroll())
	}
	ui.draw()
	text = screenText(screen)
	if !strings.Contains(text, "Frame 9") {
		t.Fatal("last frame missing after scrolling to the bottom")
	}
	if strings.Contains(text, "Frame 0") {
		t.Fatal("first frame still visible at the bottom")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if ui.scroll != ui.maxScroll() {
		t.Fatalf("scroll passed the bottom: %d", ui.scroll)
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModNone))
	if ui.scroll != 0 {
		t.Fatalf("scroll = %d after Home", ui.scroll)
	}
	ui.draw()
	if !strings.Contains(screenText(screen), "Frame 0") {
		t.Fatal("first frame missing after scrolling to the top")
	}

	ui.handleKey(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone))
	ui.SetTab("Memory")
	if ui.scroll != 0 {
		t.Fatalf("scroll = %d after tab switch", ui.scroll)
	}
}

func TestScrollClipKeepsChrome(t *testing.T) {
	ui, screen := newTallUI(t, 40, 16, 10)
	ui.handleKey(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone))
	ui.draw()

	cells, width, height := screen.GetContents()
	rowText := func(y int) string {
		var b strings.Builder
		for x := range width {
			b.WriteString(string(cells[y*width+x].Runes))
		}
		return b.String()
	}
	if !strings.Contains(rowText(0), "CPU") {
		t.Fatal("tab bar overwritten")
	}
	if got := strings.Count(rowText(1), "─"); got != width {
		t.Fatalf("separator overwritten: %d of %d cells", got, width)
	}
	if !strings.Contains(rowText(height-1), "type") {
		t.Fatal("footer overwritten")
	}
}
