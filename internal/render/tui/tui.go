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
		u.moveFrame(1)
	case u.keymap.down.matches(event):
		u.moveFrame(-1)
	case u.keymap.pageUp.matches(event):
		u.moveType(1)
	case u.keymap.pageDown.matches(event):
		u.moveType(-1)
	}
	return false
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
}

func (u *UI) moveFrame(delta int) {
	for _, kind := range []model.FrameKind{
		model.KindCore,
		model.KindDIMM,
		model.KindCard,
		model.KindCPUType,
	} {
		if u.shiftSelection(kind, delta) {
			return
		}
	}
}

func (u *UI) moveType(delta int) {
	u.shiftSelection(model.KindCPUType, delta)
}

func (u *UI) shiftSelection(kind model.FrameKind, delta int) bool {
	indices := frameIndices(u.currentTab(), kind)
	if len(indices) == 0 {
		return false
	}
	next := stepIndex(indices, selectionIndex(u.selection, kind), delta)
	setSelectionIndex(&u.selection, kind, next)
	return true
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
	}
	return ""
}

func frameIndices(tab model.Tab, kind model.FrameKind) []int {
	indices := make([]int, 0, len(tab.Frames))
	for _, frame := range tab.Frames {
		if frame.Kind != kind {
			continue
		}
		indices = append(indices, frame.Index)
	}
	for i := 1; i < len(indices); i++ {
		for j := i; j > 0 && indices[j] < indices[j-1]; j-- {
			indices[j], indices[j-1] = indices[j-1], indices[j]
		}
	}
	return indices
}

func stepIndex(indices []int, current, delta int) int {
	position := 0
	for i, index := range indices {
		if index == current {
			position = i
			break
		}
	}
	position += delta
	if position < 0 {
		position = 0
	}
	if position >= len(indices) {
		position = len(indices) - 1
	}
	return indices[position]
}

func selectionIndex(selection model.Selection, kind model.FrameKind) int {
	switch kind {
	case model.KindCPUType:
		return selection.Type
	case model.KindCore:
		return selection.Core
	case model.KindDIMM:
		return selection.Stick
	case model.KindCard:
		return selection.GPU
	}
	return 0
}

func setSelectionIndex(selection *model.Selection, kind model.FrameKind, value int) {
	switch kind {
	case model.KindCPUType:
		selection.Type = value
	case model.KindCore:
		selection.Core = value
	case model.KindDIMM:
		selection.Stick = value
	case model.KindCard:
		selection.GPU = value
	}
}
