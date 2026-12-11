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
)

const (
	chromeHeight = 2
	tabBarRow    = 0
	tabGapWidth  = 1
	leftMarker   = "‹"
	rightMarker  = "›"
	markerWidth  = 1
)

type tabHit struct {
	index int
	start int
	end   int
}

type tabBarLayout struct {
	text string
	hits []tabHit
}

func layoutTabBar(tabs []model.Tab, active int, width int, styles *Styles) tabBarLayout {
	if width <= 0 || len(tabs) == 0 {
		return tabBarLayout{}
	}
	available := width - screenMargin
	if available <= 0 {
		return tabBarLayout{}
	}
	labels := make([]string, 0, len(tabs))
	for _, tab := range tabs {
		labels = append(labels, " "+tab.Name+" ")
	}
	active = min(max(active, 0), len(labels)-1)
	if windowWidth(labels, 0, len(labels)) <= available {
		return assembleTabBar(labels, active, 0, len(labels), styles)
	}
	start := active
	end := active + 1
	for {
		changed := false
		if end < len(labels) && windowWidth(labels, start, end+1) <= available {
			end++
			changed = true
		}
		if start > 0 && windowWidth(labels, start-1, end) <= available {
			start--
			changed = true
		}
		if !changed {
			break
		}
	}
	if windowWidth(labels, start, end) > available {
		label := truncate(labels[active], available)
		return assembleTabBar([]string{
			label,
		}, 0, 0, 1, styles)
	}
	return assembleTabBar(labels, active, start, end, styles)
}

func assembleTabBar(labels []string, active, start, end int, styles *Styles) tabBarLayout {
	segments := make([]string, 0, end-start+2)
	indexes := make([]int, 0, end-start+2)
	if start > 0 {
		segments = append(segments, styles.Separator.Render(leftMarker))
		indexes = append(indexes, -1)
	}
	for index := start; index < end; index++ {
		style := styles.TabBar
		if index == active {
			style = styles.ActiveTab
		}
		segments = append(segments, style.Render(labels[index]))
		indexes = append(indexes, index)
	}
	if end < len(labels) {
		segments = append(segments, styles.Separator.Render(rightMarker))
		indexes = append(indexes, -1)
	}
	var builder strings.Builder
	builder.WriteString(spaces(screenMargin))
	x := screenMargin
	hits := make([]tabHit, 0, len(segments))
	for position, segment := range segments {
		if position > 0 {
			builder.WriteString(spaces(tabGapWidth))
			x += tabGapWidth
		}
		builder.WriteString(segment)
		width := styleWidth(segment)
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

func windowWidth(labels []string, start, end int) int {
	width := 0
	for index := start; index < end; index++ {
		width += styleWidth(labels[index])
	}
	if end > start {
		width += (end - start - 1) * tabGapWidth
	}
	if start > 0 {
		width += markerWidth + tabGapWidth
	}
	if end < len(labels) {
		width += markerWidth + tabGapWidth
	}
	return width
}

func renderTabBar(tabs []model.Tab, active int, width int, styles *Styles) string {
	return layoutTabBar(tabs, active, width, styles).text
}

func renderSeparator(width int, styles *Styles) string {
	if width <= 0 {
		return ""
	}
	return styles.Separator.Render(strings.Repeat("─", width))
}

func (m *Model) tabIndexAt(x int) int {
	layout := layoutTabBar(m.tabs, m.tabIndex, m.width, m.styles)
	for _, hit := range layout.hits {
		if x >= hit.start && x < hit.end {
			return hit.index
		}
	}
	return -1
}
