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

const (
	masterDetailMinBodyWidth = 90
	masterTableWidth         = 54
	masterGapWidth           = 1
	shellChromeRows          = 5
	shellTabStripRows        = 1
	shellBorderWidth         = 1
	shellPaddingWidth        = 1
	shellHeaderRow           = 1
	shellSeparatorRow        = 2
	shellFooterOffset        = 2
)

type rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

type shellLayout struct {
	Outer         rect
	Header        rect
	Separator     rect
	Body          rect
	TabStrip      rect
	Content       rect
	Table         rect
	Detail        rect
	Footer        rect
	DetailVisible bool
}

type fieldRef struct {
	Tab     string
	Section string
	Label   string
}

func (r fieldRef) key() string {
	return r.Tab + "\x00" + r.Section + "\x00" + r.Label
}

func layoutShell(width, height int) shellLayout {
	var layout shellLayout
	if width <= 0 || height <= 0 {
		return layout
	}
	layout.Outer = rect{
		Width:  width,
		Height: height,
	}
	bodyX := shellBorderWidth + shellPaddingWidth
	bodyWidth := max(width-2*bodyX, 0)
	bodyY := shellHeaderRow + shellSeparatorRow
	bodyHeight := max(height-shellChromeRows, 0)
	layout.Header = rect{
		X:      bodyX,
		Y:      shellHeaderRow,
		Width:  bodyWidth,
		Height: 1,
	}
	layout.Separator = rect{
		Y:      shellSeparatorRow,
		Width:  width,
		Height: 1,
	}
	layout.Body = rect{
		X:      bodyX,
		Y:      bodyY,
		Width:  bodyWidth,
		Height: bodyHeight,
	}
	layout.TabStrip = rect{
		X:      bodyX,
		Y:      bodyY,
		Width:  bodyWidth,
		Height: min(shellTabStripRows, bodyHeight),
	}
	contentY := bodyY + shellTabStripRows
	contentHeight := max(bodyHeight-shellTabStripRows, 0)
	layout.Content = rect{
		X:      bodyX,
		Y:      contentY,
		Width:  bodyWidth,
		Height: contentHeight,
	}
	layout.Footer = rect{
		X:      bodyX,
		Y:      height - shellFooterOffset,
		Width:  bodyWidth,
		Height: 1,
	}
	layout.DetailVisible = bodyWidth >= masterDetailMinBodyWidth
	tableWidth := masterTableWidth
	if !layout.DetailVisible {
		tableWidth = bodyWidth
	}
	layout.Table = rect{
		X:      bodyX,
		Y:      contentY,
		Width:  tableWidth,
		Height: contentHeight,
	}
	if layout.DetailVisible {
		layout.Detail = rect{
			X:      bodyX + masterTableWidth + masterGapWidth,
			Y:      contentY,
			Width:  max(bodyWidth-masterTableWidth-masterGapWidth, 0),
			Height: contentHeight,
		}
	}
	return layout
}
