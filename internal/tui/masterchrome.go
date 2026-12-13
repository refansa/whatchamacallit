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
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

const masterTabGap = 3

type tabHit struct {
	index int
	start int
	end   int
}

type tabBarLayout struct {
	text string
	hits []tabHit
}

func masterHeader(tab string, width int, styles *Styles) string {
	return masterHeaderAt(tab, width, styles, time.Now())
}

func masterHeaderAt(tab string, width int, styles *Styles, now time.Time) string {
	line := alignMasterLine(width, tab, now.Format("15:04:05"))
	return styles.Header.Render(line)
}

func masterTabLine(tabs []model.Tab, active, width int, styles *Styles) string {
	return truncate(layoutMasterTabs(tabs, active, width, styles).text, width)
}

func layoutMasterTabs(tabs []model.Tab, active, width int, styles *Styles) tabBarLayout {
	if width <= 0 || len(tabs) == 0 {
		return tabBarLayout{}
	}
	active = min(max(active, 0), len(tabs)-1)
	labels := make([]string, 0, len(tabs))
	for index, tab := range tabs {
		marker := ""
		if index == active {
			marker = "● "
		}
		labels = append(labels, marker+tab.Name)
	}
	if masterWindowWidth(labels, 0, len(labels)) <= width {
		return assembleMasterTabs(labels, active, 0, len(labels), styles)
	}
	start := active
	end := active + 1
	for {
		changed := false
		if end < len(labels) && masterWindowWidth(labels, start, end+1) <= width {
			end++
			changed = true
		}
		if start > 0 && masterWindowWidth(labels, start-1, end) <= width {
			start--
			changed = true
		}
		if !changed {
			break
		}
	}
	return assembleMasterTabs(labels, active, start, end, styles)
}

func assembleMasterTabs(labels []string, active, start, end int, styles *Styles) tabBarLayout {
	parts := make([]string, 0, end-start+2)
	indexes := make([]int, 0, end-start+2)
	if start > 0 {
		parts = append(parts, styles.Separator.Render("‹"))
		indexes = append(indexes, -1)
	}
	for index := start; index < end; index++ {
		style := styles.TabBar
		if index == active {
			style = styles.ActiveTab
		}
		parts = append(parts, style.Render(labels[index]))
		indexes = append(indexes, index)
	}
	if end < len(labels) {
		parts = append(parts, styles.Separator.Render("›"))
		indexes = append(indexes, -1)
	}
	var builder strings.Builder
	x := 0
	hits := make([]tabHit, 0, len(parts))
	for position, part := range parts {
		if position > 0 {
			builder.WriteString(spaces(masterTabGap))
			x += masterTabGap
		}
		builder.WriteString(part)
		width := styleWidth(part)
		if indexes[position] >= 0 {
			hits = append(hits, tabHit{
				index: indexes[position],
				start: x,
				end:   x + width,
			})
		}
		x += width
	}
	return tabBarLayout{
		text: builder.String(),
		hits: hits,
	}
}

func masterTabIndexAt(x int, tabs []model.Tab, active, width int, styles *Styles) int {
	layout := layoutMasterTabs(tabs, active, width, styles)
	for _, hit := range layout.hits {
		if x >= hit.start && x < hit.end {
			return hit.index
		}
	}
	return -1
}

func masterWindowWidth(labels []string, start, end int) int {
	if end <= start {
		return 0
	}
	width := (end - start - 1) * masterTabGap
	for index := start; index < end; index++ {
		width += styleWidth(labels[index])
	}
	if start > 0 {
		width += 1 + masterTabGap
	}
	if end < len(labels) {
		width += 1 + masterTabGap
	}
	return width
}

func (m *Model) masterFooter(width int, scroll string) string {
	line := alignMasterLine(width, strings.Join(m.footerHints(), "   "), scroll)
	return m.styles.Footer.Render(line)
}

func (m *Model) footerHints() []string {
	hints := []string{
		"↑/↓ rows",
		bindingLabel(m.masterKeys.Detail) + " detail",
	}
	if _, ok := m.runnerForTab(); ok {
		hints = append(hints, bindingLabel(m.masterKeys.Bench)+" bench")
	}
	if _, ok := m.modeCyclerForTab(); ok {
		hints = append(hints, bindingLabel(m.masterKeys.Mode)+" mode")
	}
	if _, ok := m.testerForTab(); ok {
		hints = append(hints, bindingLabel(m.masterKeys.Test)+" test")
	}
	return append(hints,
		bindingLabel(m.masterKeys.Help)+" help",
		bindingLabel(m.masterKeys.Quit)+" quit",
	)
}

func alignMasterLine(width int, left, right string) string {
	if width <= 0 {
		return ""
	}
	gap := width - styleWidth(left) - styleWidth(right)
	if gap < 1 {
		return truncate(left+" "+right, width)
	}
	return left + spaces(gap) + right
}
