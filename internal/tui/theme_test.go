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
	"testing"

	"charm.land/lipgloss/v2"
)

const (
	shortWidth = 3
	wideWidth  = 2
	zeroWidth  = 0
)

func TestDefaultStyles(t *testing.T) {
	styles := DefaultStyles()
	if !styles.ActiveTab.GetReverse() {
		t.Fatal("active tab is not reversed")
	}
	if !styles.Separator.GetFaint() {
		t.Fatal("separator is not faint")
	}
	if !styles.Footer.GetFaint() {
		t.Fatal("footer is not faint")
	}
	if styles.FrameBorder.GetReverse() || styles.FrameBorder.GetFaint() {
		t.Fatal("frame border is not plain")
	}
}

func TestStyleWidth(t *testing.T) {
	if got := styleWidth("abc"); got != shortWidth {
		t.Fatalf("ascii width = %d", got)
	}
	if got := styleWidth("界"); got != wideWidth {
		t.Fatalf("cjk width = %d", got)
	}
	if got := styleWidth("🙂"); got != wideWidth {
		t.Fatalf("emoji width = %d", got)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", shortWidth); got != "abc" {
		t.Fatalf("ascii = %q", got)
	}
	if got := truncate("界界", wideWidth); got != "界" {
		t.Fatalf("cjk = %q", got)
	}
	if got := truncate("abc", zeroWidth); got != "" {
		t.Fatalf("zero = %q", got)
	}
}

func TestDetectStylesDarkKeepsDefault(t *testing.T) {
	styles := DetectStyles(map[string]string{}, true)
	if hasForeground(&styles.FrameTitle) {
		t.Fatal("dark theme gained a title color")
	}
	if !styles.Footer.GetFaint() || !styles.ActiveTab.GetReverse() {
		t.Fatal("dark theme lost attributes")
	}
}

func TestDetectStylesLightAddsColor(t *testing.T) {
	styles := DetectStyles(map[string]string{}, false)
	if !hasForeground(&styles.FrameTitle) {
		t.Fatal("light theme has no title color")
	}
	if !hasForeground(&styles.HelpBorder) {
		t.Fatal("light theme has no help border color")
	}
}

func TestDetectStylesNoColor(t *testing.T) {
	styles := DetectStyles(map[string]string{noColorKey: ""}, false)
	if hasForeground(&styles.FrameTitle) {
		t.Fatal("NO_COLOR left a title color")
	}
	if hasForeground(&styles.HelpBorder) {
		t.Fatal("NO_COLOR left a help color")
	}
	if !styles.Footer.GetFaint() || !styles.ActiveTab.GetReverse() {
		t.Fatal("NO_COLOR removed attributes")
	}
}

func hasForeground(style *lipgloss.Style) bool {
	_, none := style.GetForeground().(lipgloss.NoColor)
	return !none
}

func TestDetectDarkBackground(t *testing.T) {
	if DetectDarkBackground(map[string]string{}) != true {
		t.Fatal("empty environment should default to dark")
	}
	if DetectDarkBackground(map[string]string{"COLORFGBG": "15;0"}) != true {
		t.Fatal("COLORFGBG 15;0 should be dark")
	}
	if DetectDarkBackground(map[string]string{"COLORFGBG": "0;15"}) != false {
		t.Fatal("COLORFGBG 0;15 should be light")
	}
	if DetectDarkBackground(map[string]string{"COLORFGBG": "bogus"}) != true {
		t.Fatal("invalid COLORFGBG should default to dark")
	}
}
