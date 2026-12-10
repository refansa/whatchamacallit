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
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

var ErrKeymap = errors.New("unknown keymap")

type UI struct {
	data       *model.Data
	screen     tcell.Screen
	collectors []model.Collector
	keymap     keymap
	refresh    time.Duration
	selection  model.Selection
	tabs       []model.Tab
	tabIndex   int
	help       bool
	scroll     int
	clipping   bool
	clipTop    int
	clipBottom int
}

func New(d *model.Data, screen tcell.Screen, collectors []model.Collector, keymapName string, refresh time.Duration) (*UI, error) {
	mapping, ok := keymaps[keymapName]
	if !ok {
		return nil, ErrKeymap
	}
	return &UI{
		data:       d,
		screen:     screen,
		collectors: collectors,
		keymap:     mapping,
		refresh:    refresh,
		tabs:       model.OrderedTabs(d),
	}, nil
}

func (u *UI) Selection() model.Selection {
	return u.selection
}

func (u *UI) SetSelection(selection model.Selection) {
	u.selection = selection
}

func (u *UI) SetTab(name string) {
	for index, tab := range u.tabs {
		if tab.Name == name {
			u.tabIndex = index
			u.scroll = 0
			return
		}
	}
}

func (u *UI) Run(ctx context.Context) error {
	if err := u.screen.Init(); err != nil {
		return err
	}
	defer u.screen.Fini()
	u.screen.HideCursor()
	u.draw()

	events := make(chan tcell.Event)
	go func() {
		for {
			event := u.screen.PollEvent()
			if event == nil {
				close(events)
				return
			}
			events <- event
		}
	}()

	ticker := time.NewTicker(u.refresh)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event, ok := <-events:
			if !ok {
				return nil
			}
			switch typed := event.(type) {
			case *tcell.EventKey:
				if u.handleKey(typed) {
					return nil
				}
			case *tcell.EventResize:
				u.screen.Sync()
			}
			u.draw()
		case <-ticker.C:
			u.refreshVisible(ctx)
			u.draw()
		}
	}
}

func (u *UI) handleKey(event *tcell.EventKey) bool {
	switch {
	case event.Key() == tcell.KeyEscape, event.Key() == tcell.KeyCtrlC:
		return true
	case event.Key() == tcell.KeyRune && event.Rune() == 'q':
		return true
	case u.keymap.help.matches(event):
		u.help = !u.help
	case u.keymap.left.matches(event):
		u.moveTab(-1)
	case u.keymap.right.matches(event):
		u.moveTab(1)
	case u.keymap.up.matches(event):
		u.scrollBy(-u.scrollStep())
	case u.keymap.down.matches(event):
		u.scrollBy(u.scrollStep())
	case u.keymap.scrollTop.matches(event):
		u.scrollTo(0)
	case u.keymap.scrollBottom.matches(event):
		u.scrollTo(u.maxScroll())
	case u.keymap.toggle.matches(event):
		u.toggleRunner()
	case u.keymap.mode.matches(event):
		u.cycleRunnerMode()
	case u.keymap.test.matches(event):
		u.cycleTester()
	}
	return false
}

func (u *UI) toggleRunner() {
	for _, collector := range u.collectors {
		if collectorTab(collector.Name()) != u.currentTab().Name {
			continue
		}
		runner, ok := collector.(model.Runner)
		if !ok {
			return
		}
		if runner.Running() {
			runner.Stop()
			return
		}
		runner.Start()
		return
	}
}

func (u *UI) cycleRunnerMode() {
	for _, collector := range u.collectors {
		if collectorTab(collector.Name()) != u.currentTab().Name {
			continue
		}
		if cycler, ok := collector.(model.ModeCycler); ok {
			cycler.CycleMode()
		}
		return
	}
}

func (u *UI) cycleTester() {
	for _, collector := range u.collectors {
		if collectorTab(collector.Name()) != u.currentTab().Name {
			continue
		}
		if cycler, ok := collector.(model.TestCycler); ok {
			cycler.CycleTest()
		}
		return
	}
}

func (u *UI) currentTab() model.Tab {
	return u.tabs[u.tabIndex]
}

func (u *UI) moveTab(delta int) {
	next := u.tabIndex + delta
	if next < 0 || next >= len(u.tabs) {
		return
	}
	u.tabIndex = next
	u.scroll = 0
}

func (u *UI) contentHeight() int {
	total := 0
	for _, frame := range u.currentTab().Frames {
		if !render.SelectedFrame(frame, u.selection) {
			continue
		}
		if total > 0 {
			total += frameGap
		}
		total += len(frame.Labels) + 2*frameBorder
	}
	return total
}

func (u *UI) viewportHeight() int {
	_, height := u.screen.Size()
	return max(0, height-footerOffset-contentRow)
}

func (u *UI) maxScroll() int {
	return max(0, u.contentHeight()-u.viewportHeight())
}

func (u *UI) clampScroll() {
	if u.scroll < 0 {
		u.scroll = 0
	}
	if maximum := u.maxScroll(); u.scroll > maximum {
		u.scroll = maximum
	}
}

func (u *UI) scrollStep() int {
	return max(1, u.viewportHeight()/2)
}

func (u *UI) scrollBy(delta int) {
	u.scroll += delta
	u.clampScroll()
}

func (u *UI) scrollTo(offset int) {
	u.scroll = offset
	u.clampScroll()
}

func (u *UI) refreshVisible(ctx context.Context) {
	tab := u.currentTab().Name
	for _, collector := range u.collectors {
		if collectorTab(collector.Name()) != tab {
			continue
		}
		model.Run(ctx, u.data, []model.Collector{
			collector,
		})
	}
	u.tabs = model.OrderedTabs(u.data)
}

func collectorTab(name string) string {
	switch name {
	case "system":
		return "System"
	case "user":
		return "User"
	case "cpu":
		return "CPU"
	case "caches":
		return "Caches"
	case "motherboard":
		return "Motherboard"
	case "memory":
		return "Memory"
	case "about":
		return "About"
	case "bench":
		return "Bench"
	case "graphics":
		return "Graphics"
	}
	return ""
}
