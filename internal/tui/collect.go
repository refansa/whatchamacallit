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

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	tabSystem      = "System"
	tabUser        = "User"
	tabCPU         = "CPU"
	tabCaches      = "Caches"
	tabMotherboard = "Motherboard"
	tabMemory      = "Memory"
	tabGraphics    = "Graphics"
	tabBench       = "Bench"
	tabAbout       = "About"
)

type collectedMsg struct {
	data *model.Data
	tab  string
	id   uint64
	errs []error
}

func cloneData(source *model.Data) *model.Data {
	if source == nil {
		return &model.Data{}
	}
	clone := &model.Data{}
	clone.Selection = source.Selection
	clone.Tabs = make([]model.Tab, len(source.Tabs))
	for index := range source.Tabs {
		clone.Tabs[index] = cloneTab(source.Tabs[index])
	}
	return clone
}

func cloneTab(tab model.Tab) model.Tab {
	clone := tab
	clone.Frames = make([]model.Frame, len(tab.Frames))
	for index := range tab.Frames {
		clone.Frames[index] = cloneFrame(tab.Frames[index])
	}
	return clone
}

func cloneFrame(frame model.Frame) model.Frame {
	clone := frame
	clone.Labels = make([]model.Label, len(frame.Labels))
	copy(clone.Labels, frame.Labels)
	return clone
}

func collectCmd(data *model.Data, collectors []model.Collector, tab string) tea.Cmd {
	return collectCmdID(data, collectors, tab, 0)
}

func collectCmdID(data *model.Data, collectors []model.Collector, tab string, id uint64) tea.Cmd {
	return func() tea.Msg {
		snapshot := cloneData(data)
		errs := model.Run(context.Background(), snapshot, collectors)
		return collectedMsg{
			data: snapshot,
			tab:  tab,
			id:   id,
			errs: errs,
		}
	}
}

func collectorsForTab(collectors []model.Collector, tab string) []model.Collector {
	selected := make([]model.Collector, 0, len(collectors))
	for _, collector := range collectors {
		if collectorTab(collector.Name()) == tab {
			selected = append(selected, collector)
		}
	}
	return selected
}

func collectorTab(name string) string {
	switch name {
	case "system":
		return tabSystem
	case "user":
		return tabUser
	case "cpu":
		return tabCPU
	case "caches":
		return tabCaches
	case "motherboard":
		return tabMotherboard
	case "memory":
		return tabMemory
	case "graphics":
		return tabGraphics
	case "bench":
		return tabBench
	case "about":
		return tabAbout
	default:
		return ""
	}
}
