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
)

func TestLayoutShellWide(t *testing.T) {
	layout := layoutShell(100, 40)
	if layout.Outer.Width != 100 || layout.Outer.Height != 40 {
		t.Fatalf("outer = %+v", layout.Outer)
	}
	if layout.Body.X != 2 || layout.Body.Y != 3 || layout.Body.Width != 96 || layout.Body.Height != 35 {
		t.Fatalf("body = %+v", layout.Body)
	}
	if layout.TabStrip.Height != 1 || layout.Content.Height != 34 {
		t.Fatalf("tab strip = %+v content = %+v", layout.TabStrip, layout.Content)
	}
	if !layout.DetailVisible {
		t.Fatal("detail hidden at 100 columns")
	}
	if layout.Table.Width != 54 || layout.Table.Height != 34 {
		t.Fatalf("table = %+v", layout.Table)
	}
	if layout.Detail.X != 57 || layout.Detail.Width != 41 || layout.Detail.Height != 34 {
		t.Fatalf("detail = %+v", layout.Detail)
	}
	if layout.Footer.Y != 38 || layout.Footer.Height != 1 {
		t.Fatalf("footer = %+v", layout.Footer)
	}
}

func TestLayoutShellBreakpoint(t *testing.T) {
	wide := layoutShell(94, 40)
	if !wide.DetailVisible {
		t.Fatal("detail hidden at 90 body columns")
	}
	if wide.Detail.Width != 35 {
		t.Fatalf("detail width = %d", wide.Detail.Width)
	}
	narrow := layoutShell(93, 40)
	if narrow.DetailVisible {
		t.Fatal("detail visible at 89 body columns")
	}
	if narrow.Table.Width != 89 {
		t.Fatalf("table width = %d", narrow.Table.Width)
	}
	if narrow.Detail != (rect{}) {
		t.Fatalf("detail = %+v", narrow.Detail)
	}
}

func TestLayoutShellNarrow(t *testing.T) {
	layout := layoutShell(40, 16)
	if layout.Body.Width != 36 || layout.Body.Height != 11 {
		t.Fatalf("body = %+v", layout.Body)
	}
	if layout.Content.Width != 36 || layout.Content.Height != 10 {
		t.Fatalf("content = %+v", layout.Content)
	}
	if layout.Table.Width != 36 || layout.Table.Height != 10 {
		t.Fatalf("table = %+v", layout.Table)
	}
	if layout.DetailVisible {
		t.Fatal("detail visible at 40 columns")
	}
}

func TestShellFrameFillsScreen(t *testing.T) {
	body := strings.TrimSuffix(strings.Repeat(strings.Repeat("b", 36)+"\n", 11), "\n")
	got := renderShellFrame(40, 16, "CPU", body, "footer")
	lines := strings.Split(got, "\n")
	if len(lines) != 16 {
		t.Fatalf("lines = %d", len(lines))
	}
	for index, line := range lines {
		if width := styleWidth(line); width != 40 {
			t.Fatalf("line %d width = %d: %q", index, width, line)
		}
	}
	if !strings.Contains(lines[0], shellTitle) {
		t.Fatalf("top = %q", lines[0])
	}
	if !strings.Contains(lines[1], "CPU") {
		t.Fatalf("header = %q", lines[1])
	}
	if !strings.HasPrefix(lines[15], "╰") {
		t.Fatalf("bottom = %q", lines[15])
	}
}

func TestFieldRefKey(t *testing.T) {
	first := fieldRef{
		Tab:     "CPU",
		Section: "Processor",
		Label:   "Vendor",
	}
	same := fieldRef{
		Tab:     "CPU",
		Section: "Processor",
		Label:   "Vendor",
	}
	other := fieldRef{
		Tab:     "CPU",
		Section: "Processor",
		Label:   "Model",
	}
	if first.key() != same.key() {
		t.Fatal("identical refs have different keys")
	}
	if first.key() == other.key() {
		t.Fatal("different refs have the same key")
	}
}
