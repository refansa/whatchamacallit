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

func wideData() *model.Data {
	data := &model.Data{}
	frame := data.Tab("CPU").Frame("Processor")
	frame.Set("CJK", model.Known("界"))
	frame.Set("Emoji", model.Known("🙂"))
	frame.Set("Combining", model.Known("e\u0301"))
	frame.Set("Styled", model.Known("\x1b[31mred\x1b[0m"))
	return data
}

func TestMasterViewWidths(t *testing.T) {
	for _, size := range []struct {
		width  int
		height int
	}{
		{
			width:  wideScreen,
			height: testHeight,
		},
		{
			width:  narrowScreen,
			height: 16,
		},
	} {
		m := newModel(wideData(), nil, model.Selection{}, time.Minute)
		m.width = size.width
		m.height = size.height
		m.SetTab("CPU")
		got := m.masterDetailView()
		lines := strings.Split(got, "\n")
		if len(lines) != size.height {
			t.Fatalf("width %d lines = %d", size.width, len(lines))
		}
		for index, line := range lines {
			if width := styleWidth(line); width > size.width {
				t.Fatalf("width %d line %d = %d", size.width, index, width)
			}
		}
	}
}
