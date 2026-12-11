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
)

const (
	wideBar   = 100
	narrowBar = 40
)

func chromeTabs() []model.Tab {
	data := &model.Data{}
	names := []string{
		"CPU",
		"Caches",
		"Motherboard",
		"Memory",
		"System",
		"Graphics",
		"Bench",
		"About",
		"User",
	}
	for _, name := range names {
		data.Tab(name)
	}
	return model.OrderedTabs(data)
}

func TestTabBarShowsAllAtWideWidth(t *testing.T) {
	tabs := chromeTabs()
	bar := renderTabBar(tabs, 0, wideBar, DefaultStyles())
	for _, tab := range tabs {
		if !strings.Contains(bar, tab.Name) {
			t.Fatalf("%q missing from %q", tab.Name, bar)
		}
	}
	if got := styleWidth(bar); got > wideBar {
		t.Fatalf("bar width = %d", got)
	}
	if !strings.Contains(bar, "\x1b[7m") {
		t.Fatal("active tab is not reversed")
	}
}

func TestTabBarDropsOverflow(t *testing.T) {
	bar := renderTabBar(chromeTabs(), 0, narrowBar, DefaultStyles())
	if !strings.Contains(bar, "CPU") {
		t.Fatal("first tab missing")
	}
	if strings.Contains(bar, "User") {
		t.Fatalf("overflow tab rendered: %q", bar)
	}
	if got := styleWidth(bar); got > narrowBar {
		t.Fatalf("bar width = %d", got)
	}
}

func TestSeparatorWidth(t *testing.T) {
	separator := renderSeparator(narrowBar, DefaultStyles())
	if got := styleWidth(separator); got != narrowBar {
		t.Fatalf("separator width = %d", got)
	}
}

func TestHiddenTabSkipped(t *testing.T) {
	data := &model.Data{}
	data.Tab("CPU")
	data.Tab("Graphics").Hidden = true
	data.Tab("User")
	bar := renderTabBar(model.OrderedTabs(data), 0, wideBar, DefaultStyles())
	if strings.Contains(bar, "Graphics") {
		t.Fatalf("hidden tab rendered: %q", bar)
	}
}

func TestTabBarKeepsActiveVisible(t *testing.T) {
	tabs := chromeTabs()
	for active := range tabs {
		bar := renderTabBar(tabs, active, narrowBar, DefaultStyles())
		if !strings.Contains(bar, tabs[active].Name) {
			t.Fatalf("active %q missing from %q", tabs[active].Name, bar)
		}
		if got := styleWidth(bar); got > narrowBar {
			t.Fatalf("active %d width = %d", active, got)
		}
	}
	if !strings.Contains(renderTabBar(tabs, len(tabs)-1, narrowBar, DefaultStyles()), "‹") {
		t.Fatal("left marker missing")
	}
}

func TestTabBarWideHasNoMarkers(t *testing.T) {
	bar := renderTabBar(chromeTabs(), 0, wideBar, DefaultStyles())
	if strings.Contains(bar, "‹") || strings.Contains(bar, "›") {
		t.Fatalf("marker at wide width: %q", bar)
	}
}

func TestTabBarNarrowWidths(t *testing.T) {
	widths := []int{
		10,
		20,
		narrowBar,
	}
	for _, width := range widths {
		bar := renderTabBar(chromeTabs(), 4, width, DefaultStyles())
		if got := styleWidth(bar); got > width {
			t.Fatalf("width %d: bar = %d", width, got)
		}
	}
}

func TestTabIndexAt(t *testing.T) {
	m := newModel(&model.Data{}, nil, model.Selection{}, time.Minute)
	m.tabs = chromeTabs()
	m.width = narrowBar
	layout := layoutTabBar(m.tabs, 0, m.width, m.styles)
	for _, hit := range layout.hits {
		if got := m.tabIndexAt(hit.start); got != hit.index {
			t.Fatalf("x %d = %d, want %d", hit.start, got, hit.index)
		}
	}
}
