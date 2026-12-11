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

const (
	narrowFooter = 20
	wideFooter   = 100
)

func TestFooterContents(t *testing.T) {
	m := tallModel(t, tallCount)
	m.width = wideFooter
	footer := m.footerString()
	if !strings.Contains(footer, "type 0  core 0  stick 0  gpu 0") {
		t.Fatalf("footer = %q", footer)
	}
	if !strings.Contains(footer, "help") || !strings.Contains(footer, "q quit") {
		t.Fatalf("footer hints missing: %q", footer)
	}
	if !strings.Contains(footer, "scroll 0/") {
		t.Fatalf("scroll position missing: %q", footer)
	}
}

func TestFooterShowsScroll(t *testing.T) {
	m := tallModel(t, tallCount)
	m.viewport.GotoBottom()
	footer := m.footerString()
	if !strings.Contains(footer, "scroll") {
		t.Fatalf("footer = %q", footer)
	}
	if got := styleWidth(footer); got > m.width {
		t.Fatalf("footer width = %d", got)
	}
}

func TestFooterClipsAtNarrowWidth(t *testing.T) {
	m := tallModel(t, tallCount)
	m.width = narrowFooter
	footer := m.footerString()
	if got := styleWidth(footer); got > narrowFooter {
		t.Fatalf("footer width = %d", got)
	}
}
