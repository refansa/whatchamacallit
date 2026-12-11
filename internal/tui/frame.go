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

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

const (
	frameBorder  = 1
	cellPadding  = 1
	labelGap     = 2
	screenMargin = 1
	minBoxWidth  = 4
)

func renderFrame(frame model.Frame, screenWidth int, styles *Styles) string {
	labelWidth := 0
	valueWidth := 0
	for _, label := range frame.Labels {
		labelWidth = max(labelWidth, styleWidth(label.Name))
		valueWidth = max(valueWidth, styleWidth(render.ValueText(label.Value)))
	}
	contentWidth := labelWidth + valueWidth + labelGap + 2*cellPadding + 2*frameBorder
	boxWidth := min(contentWidth, screenWidth-2*screenMargin)
	if boxWidth < minBoxWidth {
		return ""
	}
	interior := boxWidth - 2*frameBorder
	title := truncate(" "+frame.Name+" ", interior)
	fill := interior - styleWidth(title)
	lines := make([]string, 0, len(frame.Labels)+2)
	lines = append(lines, frameTop(title, fill, styles))
	for _, label := range frame.Labels {
		lines = append(lines, frameRow(label, labelWidth, valueWidth, interior, styles))
	}
	lines = append(lines, frameBottom(interior, styles))
	return strings.Join(lines, "\n")
}

func frameHeight(frame model.Frame) int {
	return len(frame.Labels) + 2*frameBorder
}

func frameTop(title string, fill int, styles *Styles) string {
	return styles.FrameBorder.Render("┌") +
		styles.FrameTitle.Render(title) +
		styles.FrameBorder.Render(strings.Repeat("─", max(fill, 0))+"┐")
}

func frameRow(label model.Label, labelWidth, valueWidth, interior int, styles *Styles) string {
	content := spaces(cellPadding) +
		padRight(styles.Label.Render(label.Name), labelWidth) +
		spaces(labelGap) +
		padRight(styles.Value.Render(render.ValueText(label.Value)), valueWidth) +
		spaces(cellPadding)
	content = padRight(truncate(content, interior), interior)
	return styles.FrameBorder.Render("│") + content + styles.FrameBorder.Render("│")
}

func frameBottom(interior int, styles *Styles) string {
	return styles.FrameBorder.Render("└" + strings.Repeat("─", interior) + "┘")
}

func padRight(text string, width int) string {
	if padding := width - styleWidth(text); padding > 0 {
		return text + strings.Repeat(" ", padding)
	}
	return text
}

func spaces(count int) string {
	return strings.Repeat(" ", max(count, 0))
}
