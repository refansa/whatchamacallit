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

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

const (
	helpColumn     = 21
	helpBorder     = 1
	helpPadding    = 1
	minHelpWidth   = 4
	minHelpHeight  = 3
	helpTitle      = " Help "
	overlayZIndex  = 1
	zeroCoordinate = 0
)

func masterHelpRows(keys *KeyMap) []string {
	labels := []string{
		"Left / previous tab",
		"Right / next tab",
		"Previous row",
		"Next row",
		"Page up",
		"Page down",
		"First row",
		"Last row",
		"Toggle detail",
		"Start / stop bench",
		"Cycle bench mode",
		"Cycle cache test",
		"Toggle help",
		"Close layer",
		"Quit",
	}
	bindings := []key.Binding{
		keys.Left,
		keys.Right,
		keys.Up,
		keys.Down,
		keys.PageUp,
		keys.PageDown,
		keys.Top,
		keys.Bottom,
		keys.Detail,
		keys.Bench,
		keys.Mode,
		keys.Test,
		keys.Help,
		keys.Close,
		keys.Quit,
	}
	rows := make([]string, 0, len(labels))
	for index, label := range labels {
		rows = append(rows, fmt.Sprintf("%-*s%s", helpColumn, label, bindingLabel(bindings[index])))
	}
	return rows
}

func renderMasterHelpPanel(keys *KeyMap, width, height int, styles *Styles) string {
	rows := masterHelpRows(keys)
	maxLine := 0
	for _, row := range rows {
		maxLine = max(maxLine, styleWidth(row))
	}
	panelWidth := maxLine + 2*helpBorder + 2*helpPadding
	panelHeight := len(rows) + 2*helpBorder
	if panelWidth > width-2*screenMargin {
		panelWidth = width - 2*screenMargin
	}
	if panelHeight > height-2*screenMargin {
		panelHeight = height - 2*screenMargin
	}
	if panelWidth < minHelpWidth || panelHeight < minHelpHeight {
		return ""
	}
	if panelHeight < len(rows)+2*helpBorder {
		return ""
	}
	interior := panelWidth - 2*helpBorder
	contentWidth := interior - 2*helpPadding
	lines := make([]string, 0, panelHeight)
	title := truncate(helpTitle, interior)
	fill := interior - styleWidth(title)
	lines = append(lines, styles.HelpBorder.Render("┌")+
		styles.HelpText.Render(title)+
		styles.HelpBorder.Render(strings.Repeat("─", max(fill, 0))+"┐"))
	for _, row := range rows {
		content := padRight(truncate(row, contentWidth), contentWidth)
		lines = append(lines, styles.HelpBorder.Render("│")+
			spaces(helpPadding)+
			styles.HelpText.Render(content)+
			spaces(helpPadding)+
			styles.HelpBorder.Render("│"))
	}
	lines = append(lines, styles.HelpBorder.Render("└"+strings.Repeat("─", interior)+"┘"))
	return strings.Join(lines, "\n")
}

func overlayMasterHelp(content string, keys *KeyMap, width, height int, styles *Styles) string {
	panel := renderMasterHelpPanel(keys, width, height, styles)
	if panel == "" {
		return content
	}
	panelWidth, panelHeight := lipgloss.Size(panel)
	x := max((width-panelWidth)/2, zeroCoordinate)
	y := max((height-panelHeight)/2, screenMargin)
	compositor := lipgloss.NewCompositor(
		lipgloss.NewLayer(content),
		lipgloss.NewLayer(panel).X(x).Y(y).Z(overlayZIndex),
	)
	return compositor.Render()
}
