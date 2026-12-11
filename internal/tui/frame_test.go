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

	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	narrowScreen = 40
	mediumScreen = 60
	wideScreen   = 100
	tinyScreen   = 3
	longTitle    = "A very long frame title that must be truncated"
)

func testFrame() model.Frame {
	frame := model.Frame{}
	frame.Name = "Processor"
	frame.Set("Vendor", model.Known("Vendor A"))
	frame.Set("Cores", model.Known("8"))
	return frame
}

func TestFrameWidthsAlign(t *testing.T) {
	widths := []int{
		narrowScreen,
		mediumScreen,
		wideScreen,
	}
	for _, width := range widths {
		rendered := renderFrame(testFrame(), width, DefaultStyles())
		lines := strings.Split(rendered, "\n")
		if len(lines) != frameHeight(testFrame()) {
			t.Fatalf("width %d: lines = %d", width, len(lines))
		}
		boxWidth := styleWidth(lines[0])
		for _, line := range lines {
			if got := styleWidth(line); got != boxWidth {
				t.Fatalf("width %d: line width %d, want %d: %q", width, got, boxWidth, line)
			}
		}
	}
}

func TestFrameTitleTruncates(t *testing.T) {
	frame := testFrame()
	frame.Name = longTitle
	rendered := renderFrame(frame, narrowScreen, DefaultStyles())
	lines := strings.Split(rendered, "\n")
	boxWidth := styleWidth(lines[0])
	for _, line := range lines {
		if got := styleWidth(line); got != boxWidth {
			t.Fatalf("line width %d, want %d: %q", got, boxWidth, line)
		}
	}
	if !strings.HasPrefix(lines[0], "┌") {
		t.Fatalf("top line = %q", lines[0])
	}
}

func TestFrameMinimumWidth(t *testing.T) {
	if rendered := renderFrame(testFrame(), tinyScreen, DefaultStyles()); rendered != "" {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestFrameValueStates(t *testing.T) {
	frame := testFrame()
	frame.Set("Unknown", model.Unknown("missing"))
	frame.Set("Unavailable", model.Unavailable("missing"))
	frame.Set("Flag", model.KnownFlag(true))
	rendered := renderFrame(frame, wideScreen, DefaultStyles())
	if !strings.Contains(rendered, "—") {
		t.Fatal("unavailable marker missing")
	}
	if !strings.Contains(rendered, "yes") {
		t.Fatal("flag value missing")
	}
	if strings.Contains(rendered, "missing") {
		t.Fatal("detail leaked into the frame")
	}
}
