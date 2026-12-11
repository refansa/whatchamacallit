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

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	tinyHelpWidth  = 10
	tinyHelpHeight = 5
)

func TestHelpRows(t *testing.T) {
	rows := helpRows(keymaps[keymapArrows])
	if len(rows) != 11 {
		t.Fatalf("rows = %d", len(rows))
	}
	if !strings.Contains(rows[0], "Left / previous tab") || !strings.Contains(rows[0], "Left") {
		t.Fatalf("first row = %q", rows[0])
	}
	last := rows[len(rows)-1]
	if !strings.Contains(last, "Quit") || !strings.Contains(last, quitKey) {
		t.Fatalf("last row = %q", last)
	}
}

func TestHelpPanel(t *testing.T) {
	panel := renderHelpPanel(keymaps[keymapArrows], testWidth, testHeight, DefaultStyles())
	if !strings.Contains(panel, "Help") {
		t.Fatal("panel title missing")
	}
	if !strings.Contains(panel, "Toggle help") {
		t.Fatal("help binding missing")
	}
	if !strings.Contains(panel, "Quit") {
		t.Fatal("quit row missing")
	}
	lines := strings.Split(panel, "\n")
	width := styleWidth(lines[0])
	for _, line := range lines {
		if got := styleWidth(line); got != width {
			t.Fatalf("line width %d, want %d: %q", got, width, line)
		}
	}
}

func TestHelpOverlayKeepsContent(t *testing.T) {
	content := "underlying content"
	overlay := overlayHelp(content, keymaps[keymapArrows], testWidth, testHeight, DefaultStyles())
	if !strings.Contains(overlay, content) {
		t.Fatal("content was replaced")
	}
	if !strings.Contains(overlay, "Help") {
		t.Fatal("panel missing")
	}
}

func TestHelpTooSmall(t *testing.T) {
	content := "underlying content"
	overlay := overlayHelp(content, keymaps[keymapArrows], tinyHelpWidth, tinyHelpHeight, DefaultStyles())
	if overlay != content {
		t.Fatalf("overlay = %q", overlay)
	}
}

func TestHelpToggle(t *testing.T) {
	m := newModel(modelData(), nil, model.Selection{}, time.Second)
	message := tea.KeyPressMsg(
		tea.Key{
			Text: "h",
			Code: 'h',
		},
	)
	_, _ = m.Update(message)
	if !m.showHelp {
		t.Fatal("help did not open")
	}
	_, _ = m.Update(message)
	if m.showHelp {
		t.Fatal("help did not close")
	}
}
