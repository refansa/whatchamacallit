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
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

const (
	tabBarRow    = 0
	separatorRow = 1
	contentRow   = 2
	footerOffset = 1

	screenMargin = 1
	tabGap       = 1
	frameGap     = 1
	frameBorder  = 1
	cellPadding  = 1
	labelGap     = 2
	minBoxWidth  = 4

	panelBorder    = 1
	panelPadding   = 1
	minPanelWidth  = 4
	minPanelHeight = 3

	noKey tcell.Key = 0
)

func (u *UI) draw() {
	u.screen.Clear()
	width, height := u.screen.Size()
	u.drawTabBar(width)
	u.drawSeparator(width)
	u.clampScroll()
	u.clipping = true
	u.clipTop = contentRow
	u.clipBottom = height - footerOffset
	u.drawFrames(width, height)
	u.clipping = false
	if u.help {
		u.drawHelpPanel(width, height)
	}
	u.drawFooter(width, height)
	u.screen.Show()
}

func (u *UI) drawTabBar(width int) {
	x := screenMargin
	for index, tab := range u.tabs {
		style := tcell.StyleDefault
		if index == u.tabIndex {
			style = style.Reverse(true)
		}
		label := " " + tab.Name + " "
		if x+utf8.RuneCountInString(label) > width {
			return
		}
		u.print(x, tabBarRow, style, label)
		x += utf8.RuneCountInString(label) + tabGap
	}
}

func (u *UI) drawSeparator(width int) {
	style := tcell.StyleDefault.Dim(true)
	for x := range width {
		u.screen.SetContent(x, separatorRow, '─', nil, style)
	}
}

func (u *UI) drawFrames(width, height int) {
	limit := height - footerOffset
	top := 0
	for _, frame := range u.currentTab().Frames {
		if !render.SelectedFrame(frame, u.selection) {
			continue
		}
		boxHeight := len(frame.Labels) + 2*frameBorder
		row := contentRow + top - u.scroll
		bottom := row + boxHeight
		if bottom > contentRow && row < limit {
			u.drawFrame(row, width, frame)
		}
		top += boxHeight + frameGap
	}
}

func (u *UI) drawFrame(row, width int, frame model.Frame) {
	labelWidth, valueWidth := 0, 0
	for _, label := range frame.Labels {
		labelWidth = max(labelWidth, utf8.RuneCountInString(label.Name))
		valueWidth = max(valueWidth, utf8.RuneCountInString(render.ValueText(label.Value)))
	}

	contentWidth := labelWidth + valueWidth + labelGap + 2*cellPadding + 2*frameBorder
	boxWidth := min(contentWidth, width-2*screenMargin)
	if boxWidth < minBoxWidth {
		return
	}
	interior := boxWidth - 2*frameBorder
	title := truncateRunes(" "+frame.Name+" ", interior)
	fill := interior - utf8.RuneCountInString(title)
	u.print(screenMargin, row, tcell.StyleDefault, "┌"+title+strings.Repeat("─", fill)+"┐")

	for index, label := range frame.Labels {
		line := "│" + strings.Repeat(" ", cellPadding) +
			padRight(label.Name, labelWidth) + strings.Repeat(" ", labelGap) +
			padRight(render.ValueText(label.Value), valueWidth)
		line = truncateRunes(padRight(line, boxWidth-frameBorder), boxWidth-frameBorder)
		u.print(screenMargin, row+1+index, tcell.StyleDefault, line+"│")
	}

	u.print(screenMargin, row+len(frame.Labels)+1, tcell.StyleDefault,
		"└"+strings.Repeat("─", interior)+"┘")
}

func (u *UI) drawFooter(width, height int) {
	style := tcell.StyleDefault.Dim(true)
	selection := fmt.Sprintf("type %d  core %d  stick %d  gpu %d",
		u.selection.Type, u.selection.Core, u.selection.Stick, u.selection.GPU)
	scroll := ""
	if maximum := u.maxScroll(); maximum > 0 {
		scroll = fmt.Sprintf("  scroll %d/%d", u.scroll, maximum)
	}
	head := selection + scroll
	help := bindingLabel(u.keymap.help) + " help  q quit"
	line := head + "  " + help
	if gap := width - utf8.RuneCountInString(head) - utf8.RuneCountInString(help) - screenMargin; gap > 0 {
		line = head + strings.Repeat(" ", gap) + help
	}
	u.print(screenMargin, height-1, style, line)
}

func (u *UI) helpLines() []string {
	return []string{
		"Left / previous tab  " + bindingLabel(u.keymap.left),
		"Right / next tab     " + bindingLabel(u.keymap.right),
		"Scroll up            " + bindingLabel(u.keymap.up),
		"Scroll down          " + bindingLabel(u.keymap.down),
		"Scroll to top        " + bindingLabel(u.keymap.scrollTop),
		"Scroll to bottom     " + bindingLabel(u.keymap.scrollBottom),
		"Start / stop (Bench) " + bindingLabel(u.keymap.toggle),
		"Cycle test mode      " + bindingLabel(u.keymap.mode),
		"Cycle cache test     " + bindingLabel(u.keymap.test),
		"Toggle help          " + bindingLabel(u.keymap.help),
		"Quit                 q",
	}
}

func (u *UI) drawHelpPanel(screenWidth, screenHeight int) {
	lines := u.helpLines()
	maxLine := 0
	for _, line := range lines {
		maxLine = max(maxLine, utf8.RuneCountInString(line))
	}
	panelWidth := maxLine + 2*panelBorder + 2*panelPadding
	panelHeight := len(lines) + 2*panelBorder

	if panelWidth > screenWidth-2*screenMargin {
		panelWidth = screenWidth - 2*screenMargin
	}
	if panelHeight > screenHeight-2*screenMargin {
		panelHeight = screenHeight - 2*screenMargin
	}
	if panelWidth < minPanelWidth || panelHeight < minPanelHeight {
		return
	}

	x := max((screenWidth-panelWidth)/2, 0)
	y := max((screenHeight-panelHeight)/2, screenMargin)
	if y+panelHeight > screenHeight-footerOffset {
		y = screenHeight - footerOffset - panelHeight
	}

	interior := panelWidth - 2*panelBorder
	style := tcell.StyleDefault
	for row := range panelHeight {
		u.print(x, y+row, style, strings.Repeat(" ", panelWidth))
	}

	title := truncateRunes(" Help ", interior)
	fill := interior - utf8.RuneCountInString(title)
	u.print(x, y, style, "┌"+title+strings.Repeat("─", fill)+"┐")

	contentWidth := interior - 2*panelPadding
	for index, line := range lines {
		content := padRight(truncateRunes(line, contentWidth), contentWidth)
		u.print(x, y+1+index, style,
			"│"+strings.Repeat(" ", panelPadding)+content+strings.Repeat(" ", panelPadding)+"│")
	}

	u.print(x, y+panelHeight-1, style, "└"+strings.Repeat("─", interior)+"┘")
}

func (u *UI) print(x, y int, style tcell.Style, text string) {
	width, height := u.screen.Size()
	if y < 0 || y >= height {
		return
	}
	if u.clipping && (y < u.clipTop || y >= u.clipBottom) {
		return
	}
	for _, r := range text {
		if x >= width {
			return
		}
		u.screen.SetContent(x, y, r, nil, style)
		x++
	}
}

func bindingLabel(b binding) string {
	if b.key != noKey {
		name := tcell.KeyNames[b.key]
		if b.modifiers&tcell.ModAlt != 0 {
			return "Alt+" + name
		}
		return name
	}
	if b.modifiers&tcell.ModAlt != 0 {
		return "Alt+" + string(b.char)
	}
	return string(b.char)
}

func padRight(s string, width int) string {
	if padding := width - utf8.RuneCountInString(s); padding > 0 {
		return s + strings.Repeat(" ", padding)
	}
	return s
}

func truncateRunes(s string, width int) string {
	runes := []rune(s)
	if len(runes) <= width {
		return s
	}
	return string(runes[:width])
}
