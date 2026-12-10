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

package model

type Tab struct {
	Name         string
	Frames       []Frame
	Hidden       bool
	HiddenReason string
}

var tabOrder = []string{
	"CPU",
	"Caches",
	"Motherboard",
	"Memory",
	"System",
	"Graphics",
	"Bench",
	"About",
}

func OrderedTabs(d *Data) []Tab {
	tabs := make([]Tab, 0, len(tabOrder)+len(d.Tabs))
	seen := make(map[string]bool, len(d.Tabs))
	for _, name := range tabOrder {
		tab := Tab{
			Name: name,
		}
		if existing := d.findTab(name); existing != nil {
			if existing.Hidden {
				continue
			}
			tab = *existing
		}
		tabs = append(tabs, tab)
		seen[name] = true
	}
	for _, tab := range d.Tabs {
		if tab.Hidden || seen[tab.Name] {
			continue
		}
		tabs = append(tabs, tab)
	}
	return tabs
}

func (t *Tab) Frame(name string) *Frame {
	for i := range t.Frames {
		if t.Frames[i].Name == name {
			return &t.Frames[i]
		}
	}
	t.Frames = append(t.Frames, Frame{
		Name: name,
	})
	return &t.Frames[len(t.Frames)-1]
}
