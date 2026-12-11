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
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

type recordingCollector struct {
	name  string
	calls int
	fill  func(*model.Data)
}

func (c *recordingCollector) Name() string {
	return c.name
}

func (c *recordingCollector) Fill(_ context.Context, data *model.Data) error {
	c.calls++
	if c.fill != nil {
		c.fill(data)
	}
	return nil
}

func TestCloneDataIsolation(t *testing.T) {
	original := &model.Data{}
	original.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("A"))
	clone := cloneData(original)
	clone.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("B"))
	value, ok := labelValue(original.Tab("CPU").Frame("Processor"), "Vendor")
	if !ok || value != "A" {
		t.Fatalf("original vendor = %q", value)
	}
	value, ok = labelValue(clone.Tab("CPU").Frame("Processor"), "Vendor")
	if !ok || value != "B" {
		t.Fatalf("clone vendor = %q", value)
	}
}

func TestCollectCmdRunsOnClone(t *testing.T) {
	collector := &recordingCollector{}
	collector.name = "cpu"
	collector.fill = func(data *model.Data) {
		data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("B"))
	}
	collectors := []model.Collector{
		collector,
	}
	original := &model.Data{}
	original.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("A"))
	msg := collectCmd(original, collectors, tabCPU)()
	result, ok := msg.(collectedMsg)
	if !ok {
		t.Fatalf("message = %T", msg)
	}
	if collector.calls != 1 {
		t.Fatalf("calls = %d", collector.calls)
	}
	if result.data == original {
		t.Fatal("command reused the live data")
	}
	if result.tab != tabCPU {
		t.Fatalf("tab = %q", result.tab)
	}
	value, _ := labelValue(original.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "A" {
		t.Fatalf("original changed to %q", value)
	}
	value, _ = labelValue(result.data.Tab("CPU").Frame("Processor"), "Vendor")
	if value != "B" {
		t.Fatalf("clone value = %q", value)
	}
}

func TestCollectorsForTab(t *testing.T) {
	cpu := &recordingCollector{}
	cpu.name = "cpu"
	system := &recordingCollector{}
	system.name = "system"
	collectors := []model.Collector{
		cpu,
		system,
	}
	selected := collectorsForTab(collectors, tabCPU)
	if len(selected) != 1 || selected[0].Name() != "cpu" {
		t.Fatalf("selected = %v", selected)
	}
}

func TestCollectorTab(t *testing.T) {
	cases := map[string]string{
		"system":      tabSystem,
		"user":        tabUser,
		"cpu":         tabCPU,
		"caches":      tabCaches,
		"motherboard": tabMotherboard,
		"memory":      tabMemory,
		"graphics":    tabGraphics,
		"bench":       tabBench,
		"about":       tabAbout,
		"unknown":     "",
	}
	for name, want := range cases {
		if got := collectorTab(name); got != want {
			t.Errorf("collectorTab(%q) = %q, want %q", name, got, want)
		}
	}
}

func labelValue(frame *model.Frame, name string) (string, bool) {
	for _, label := range frame.Labels {
		if label.Name == name {
			return label.Value.Text, true
		}
	}
	return "", false
}
