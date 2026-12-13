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
	const footerWidth = 96
	shared := []string{
		"↑/↓ rows",
		"Enter detail",
		"? help",
		"q quit",
	}
	silent := []string{
		"b bench",
		"m mode",
		"t test",
	}
	plain := []string{
		tabCPU,
		tabMotherboard,
		tabMemory,
		tabSystem,
		tabGraphics,
		tabAbout,
		tabUser,
	}
	for _, tab := range plain {
		got := masterModelFor(tab).masterFooter(footerWidth, "scroll 0/5")
		assertFooterHints(t, got, shared, silent)
		if width := styleWidth(got); width != footerWidth {
			t.Fatalf("%s width = %d", tab, width)
		}
	}
	bench := masterModelFor(tabBench).masterFooter(footerWidth, "scroll 0/5")
	assertFooterHints(t, bench, []string{
		"b bench",
		"m mode",
	}, []string{
		"t test",
	})
	caches := masterModelFor(tabCaches).masterFooter(footerWidth, "scroll 0/5")
	assertFooterHints(t, caches, []string{
		"t test",
	}, []string{
		"b bench",
		"m mode",
	})
}

func TestMasterFooterMatchesCapabilities(t *testing.T) {
	m := masterModelFor(tabCPU)
	for _, tab := range m.tabs {
		m.SetTab(tab.Name)
		footer := m.masterFooter(defaultWidth, "")
		_, runner := m.runnerForTab()
		_, mode := m.modeCyclerForTab()
		_, tester := m.testerForTab()
		checks := []struct {
			hint    string
			present bool
		}{
			{
				hint:    "b bench",
				present: runner,
			},
			{
				hint:    "m mode",
				present: mode,
			},
			{
				hint:    "t test",
				present: tester,
			},
		}
		for _, check := range checks {
			present := strings.Contains(footer, check.hint)
			if present != check.present {
				t.Fatalf("%s: %q present = %v, want %v", tab.Name, check.hint, present, check.present)
			}
		}
	}
}

func TestMasterFooterWidth(t *testing.T) {
	const narrowWidth = 40
	for _, tab := range []string{
		tabCPU,
		tabBench,
		tabCaches,
	} {
		got := masterModelFor(tab).masterFooter(narrowWidth, "scroll 0/7")
		if width := styleWidth(got); width != narrowWidth {
			t.Fatalf("%s width = %d", tab, width)
		}
	}
}

func assertFooterHints(t *testing.T, footer string, present, absent []string) {
	t.Helper()
	for _, want := range present {
		if !strings.Contains(footer, want) {
			t.Errorf("missing %q in %q", want, footer)
		}
	}
	for _, unwanted := range absent {
		if strings.Contains(footer, unwanted) {
			t.Errorf("unexpected %q in %q", unwanted, footer)
		}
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
