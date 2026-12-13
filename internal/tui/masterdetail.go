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

	"charm.land/lipgloss/v2"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

const (
	masterPanelHorizontalChrome = 4
	masterPanelVerticalChrome   = 4
	masterDetailLabelWidth      = 10
	masterDetailLabelGap        = 2
	masterDetailConfidence      = "high"
	masterOverlayMaxWidth       = 60
	masterOverlayMaxHeight      = 30
)

func (m *Model) masterTableGeometry(layout *shellLayout) (int, int) {
	tableWidth := layout.Table.Width
	if !m.detailVisible && layout.DetailVisible {
		tableWidth = layout.Body.Width
	}
	width := max(tableWidth-masterPanelHorizontalChrome, masterTableMinWidth)
	height := max(layout.Content.Height-masterPanelVerticalChrome, 1)
	return width, height
}

func (m *Model) ensureMasterTable(layout *shellLayout) {
	width, height := m.masterTableGeometry(layout)
	tab := m.currentTab().Name
	if m.masterTable != nil && m.masterTab == tab && m.masterWidth == width && m.masterHeight == height {
		return
	}
	m.rebuildMasterTable()
}

func (m *Model) rebuildMasterTable() {
	layout := layoutShell(m.width, m.height)
	width, height := m.masterTableGeometry(&layout)
	previous := ""
	if m.masterTable != nil {
		previous = m.masterTable.selectedKey()
	}
	m.masterTable = newMasterTable(
		m.currentTab(),
		m.selection,
		width,
		height,
		masterTableStyles(m.styles),
	)
	m.masterTable.selectKey(previous)
	m.masterTab = m.currentTab().Name
	m.masterWidth = width
	m.masterHeight = height
}

func (m *Model) masterDetailView() string {
	layout := layoutShell(m.width, m.height)
	if layout.Outer.Width <= 0 || layout.Outer.Height <= 0 {
		return ""
	}
	keys := &m.masterKeys
	m.ensureMasterTable(&layout)
	table := m.masterTable
	tableWidth := layout.Table.Width
	if !m.detailVisible && layout.DetailVisible {
		tableWidth = layout.Body.Width
	}
	tablePanel := renderMasterPanel(
		m.currentTab().Name,
		table.View(),
		tableWidth,
		layout.Content.Height,
		&m.styles.FrameBorder,
		&m.styles.FrameTitle,
	)
	body := []string{
		masterTabLine(m.tabs, m.tabIndex, layout.TabStrip.Width, m.styles),
	}
	if layout.DetailVisible && m.detailVisible {
		detailPanel := renderMasterDetailPanel(table, m, layout.Detail.Width, layout.Detail.Height)
		body = append(body, joinMasterPanels(tablePanel, detailPanel, masterGapWidth)...)
	} else {
		body = append(body, tablePanel...)
	}
	scroll := fmt.Sprintf("scroll %d/%d", 0, table.rowCount())
	content := renderShellFrame(
		m.width,
		m.height,
		masterHeaderAt(m.currentTab().Name, layout.Header.Width, m.styles, m.currentTime()),
		strings.Join(body, "\n"),
		masterFooter(keys, layout.Footer.Width, scroll, m.styles),
	)
	if !layout.DetailVisible && m.detailOverlay {
		content = overlayMasterDetail(content, table, m, &layout)
	}
	if m.showHelp {
		content = overlayMasterHelp(content, keys, m.width, m.height, m.styles)
	}
	return content
}

func (m *Model) toggleDetail() {
	layout := layoutShell(m.width, m.height)
	if layout.DetailVisible {
		m.detailVisible = !m.detailVisible
		return
	}
	m.detailOverlay = !m.detailOverlay
}

func (m *Model) closeDetail() bool {
	if !m.detailOverlay {
		return false
	}
	m.detailOverlay = false
	return true
}

func renderMasterPanel(title, content string, width, height int, border, titleStyle *lipgloss.Style) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	if height < masterPanelVerticalChrome {
		return make([]string, height)
	}
	interior := max(width-2, 0)
	contentWidth := max(width-masterPanelHorizontalChrome, 0)
	lines := make([]string, 0, height)
	lines = append(lines,
		border.Render("╭"+strings.Repeat("─", interior)+"╮"),
		border.Render("│ ")+
			titleStyle.Render(padRight(truncate(title, contentWidth), contentWidth))+
			border.Render(" │"),
		border.Render("├"+strings.Repeat("─", interior)+"┤"),
	)
	contentLines := strings.Split(content, "\n")
	contentHeight := max(height-masterPanelVerticalChrome, 0)
	for index := range contentHeight {
		line := ""
		if index < len(contentLines) {
			line = contentLines[index]
		}
		lines = append(lines,
			border.Render("│ ")+
				padRight(truncate(line, contentWidth), contentWidth)+
				border.Render(" │"),
		)
	}
	lines = append(lines, border.Render("╰"+strings.Repeat("─", interior)+"╯"))
	return lines
}

func joinMasterPanels(left, right []string, gap int) []string {
	width := 0
	for _, line := range left {
		width = max(width, styleWidth(line))
	}
	lines := make([]string, 0, max(len(left), len(right)))
	for index := range max(len(left), len(right)) {
		leftLine := ""
		if index < len(left) {
			leftLine = left[index]
		}
		rightLine := ""
		if index < len(right) {
			rightLine = right[index]
		}
		lines = append(lines, padRight(leftLine, width)+spaces(gap)+rightLine)
	}
	return lines
}

func renderMasterDetailPanel(table *masterTable, m *Model, width, height int) []string {
	reference := table.selectedRef()
	contentWidth := max(width-masterPanelHorizontalChrome, 0)
	if reference == nil {
		return renderMasterPanel(
			"Detail",
			"No field selected.",
			width,
			height,
			&m.styles.DetailBorder,
			&m.styles.DetailTitle,
		)
	}
	value := m.valueFor(reference)
	metadata := lookupDetail(*reference)
	lines := []string{
		masterDetailLine("Field", reference.Label, contentWidth),
		masterDetailLine("Value", render.ValueText(value), contentWidth),
		masterDetailLine("State", value.State.String(), contentWidth),
	}
	if value.Detail != "" {
		lines = append(lines, masterDetailLine("Detail", value.Detail, contentWidth))
	}
	lines = append(lines,
		masterDetailLine("Source", metadata.Source, contentWidth),
		masterDetailLine("Read path", metadata.ReadPath, contentWidth),
		masterDetailLine("Confidence", masterDetailConfidence, contentWidth),
		strings.Repeat("─", contentWidth),
	)
	lines = append(lines, wrapMasterText(metadata.Description, contentWidth)...)
	return renderMasterPanel(
		"Detail",
		strings.Join(lines, "\n"),
		width,
		height,
		&m.styles.DetailBorder,
		&m.styles.DetailTitle,
	)
}

func masterDetailLine(label, value string, width int) string {
	valueWidth := max(width-masterDetailLabelWidth-masterDetailLabelGap, 0)
	return padRight(truncate(label, masterDetailLabelWidth), masterDetailLabelWidth) +
		spaces(masterDetailLabelGap) +
		truncate(value, valueWidth)
}

func wrapMasterText(text string, width int) []string {
	if width <= 0 || text == "" {
		return nil
	}
	words := strings.Fields(text)
	lines := make([]string, 0, len(words))
	current := ""
	for _, word := range words {
		if current == "" {
			current = word
			continue
		}
		if styleWidth(current)+1+styleWidth(word) <= width {
			current += " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func (m *Model) valueFor(reference *fieldRef) model.Value {
	for _, tab := range m.data.Tabs {
		if tab.Name != reference.Tab {
			continue
		}
		for _, frame := range tab.Frames {
			if frame.Name != reference.Section {
				continue
			}
			for _, label := range frame.Labels {
				if label.Name == reference.Label {
					return label.Value
				}
			}
		}
	}
	return model.Value{}
}

func overlayMasterDetail(content string, table *masterTable, m *Model, layout *shellLayout) string {
	if layout.Body.Width <= 0 || layout.Body.Height <= 0 {
		return content
	}
	panelWidth := min(masterOverlayMaxWidth, layout.Body.Width)
	panelHeight := min(masterOverlayMaxHeight, layout.Body.Height)
	panel := renderMasterDetailPanel(table, m, panelWidth, panelHeight)
	if len(panel) == 0 {
		return content
	}
	overlay := strings.Join(panel, "\n")
	x := layout.Body.X + max((layout.Body.Width-panelWidth)/2, 0)
	y := layout.Body.Y + max((layout.Body.Height-panelHeight)/2, 0)
	compositor := lipgloss.NewCompositor(
		lipgloss.NewLayer(content),
		lipgloss.NewLayer(overlay).X(x).Y(y).Z(overlayZIndex),
	)
	return compositor.Render()
}
