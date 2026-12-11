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

func TestMasterHeader(t *testing.T) {
	got := masterHeader("CPU", 96, DefaultStyles())
	if width := styleWidth(got); width != 96 {
		t.Fatalf("width = %d", width)
	}
	if !strings.Contains(got, "CPU") {
		t.Fatal("tab missing")
	}
	if !strings.Contains(got, ":") {
		t.Fatal("clock missing")
	}
}

func TestMasterTabsKeepActiveVisible(t *testing.T) {
	m := masterFixtureModel()
	wide := masterTabLine(m.tabs, 0, 96, DefaultStyles())
	if !strings.Contains(wide, "● CPU") {
		t.Fatalf("wide = %q", wide)
	}
	narrow := masterTabLine(m.tabs, len(m.tabs)-1, 36, DefaultStyles())
	if !strings.Contains(narrow, "● User") {
		t.Fatalf("narrow = %q", narrow)
	}
	if width := styleWidth(narrow); width > 36 {
		t.Fatalf("narrow width = %d", width)
	}
}

func TestMasterFooter(t *testing.T) {
	keys := masterKeyMap()
	got := masterFooter(keys, 96, "scroll 0/5", DefaultStyles())
	for _, want := range []string{
		"Enter detail",
		"b bench",
		"m mode",
		"t test",
		"? help",
		"q quit",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if width := styleWidth(got); width != 96 {
		t.Fatalf("width = %d", width)
	}
}

func TestMasterHelp(t *testing.T) {
	keys := masterKeyMap()
	rows := masterHelpRows(keys)
	text := strings.Join(rows, "\n")
	for _, want := range []string{
		"Toggle detail",
		"Start / stop bench",
		"Close layer",
		"Quit",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q", want)
		}
	}
	panel := renderMasterHelpPanel(keys, 100, 40, DefaultStyles())
	if !strings.Contains(panel, "Help") {
		t.Fatal("help title missing")
	}
	if !strings.Contains(panel, "Toggle detail") {
		t.Fatal("help row missing")
	}
}
