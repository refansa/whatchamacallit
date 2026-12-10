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

package model_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

func TestTreeReusesNamedTabAndFrame(t *testing.T) {
	d := &model.Data{}
	first := d.Tab("T").Frame("F")
	second := d.Tab("T").Frame("F")

	if first != second {
		t.Fatal("same tab and frame names should return the same frame")
	}
	if len(d.Tabs) != 1 || len(d.Tabs[0].Frames) != 1 {
		t.Fatalf("tree grew twice: %+v", d)
	}
}

func TestOrderedTabsSkipsHidden(t *testing.T) {
	d := &model.Data{}
	d.Tab("Graphics").Hidden = true
	d.Tab("System").Frame("System").Set("Hostname", model.Known("box"))

	names := make([]string, 0, len(model.OrderedTabs(d)))
	for _, tab := range model.OrderedTabs(d) {
		names = append(names, tab.Name)
	}
	for _, name := range names {
		if name == "Graphics" {
			t.Fatalf("hidden tab rendered: %v", names)
		}
	}
	if len(names) != 7 {
		t.Errorf("tabs = %v", names)
	}
}
