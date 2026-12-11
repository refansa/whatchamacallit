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
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Styles struct {
	TabBar        lipgloss.Style
	ActiveTab     lipgloss.Style
	Separator     lipgloss.Style
	FrameBorder   lipgloss.Style
	FrameTitle    lipgloss.Style
	Label         lipgloss.Style
	Value         lipgloss.Style
	Footer        lipgloss.Style
	Header        lipgloss.Style
	TableHeader   lipgloss.Style
	TableCell     lipgloss.Style
	TableSelected lipgloss.Style
	DetailBorder  lipgloss.Style
	DetailTitle   lipgloss.Style
	DetailLabel   lipgloss.Style
	DetailValue   lipgloss.Style
	HelpBorder    lipgloss.Style
	HelpText      lipgloss.Style
}

const (
	noColorKey      = "NO_COLOR"
	lightTitleColor = "6"
	lightHelpColor  = "8"
)

func DetectDarkBackground(env map[string]string) bool {
	value := env["COLORFGBG"]
	if value == "" {
		return true
	}
	parts := strings.Split(value, ";")
	index, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return true
	}
	return index < 8
}

func DetectStyles(env map[string]string, dark bool) *Styles {
	if _, ok := env[noColorKey]; ok {
		return DefaultStyles()
	}
	if dark {
		return DefaultStyles()
	}
	styles := DefaultStyles()
	picker := lipgloss.LightDark(false)
	styles.FrameTitle = styles.FrameTitle.Foreground(picker(
		lipgloss.Color(lightTitleColor),
		lipgloss.Color(lightTitleColor),
	))
	styles.HelpBorder = styles.HelpBorder.Foreground(picker(
		lipgloss.Color(lightHelpColor),
		lipgloss.Color(lightHelpColor),
	))
	return styles
}

func DefaultStyles() *Styles {
	styles := Styles{}
	styles.TabBar = lipgloss.NewStyle()
	styles.ActiveTab = lipgloss.NewStyle().Reverse(true)
	styles.Separator = lipgloss.NewStyle().Faint(true)
	styles.FrameBorder = lipgloss.NewStyle()
	styles.FrameTitle = lipgloss.NewStyle()
	styles.Label = lipgloss.NewStyle()
	styles.Value = lipgloss.NewStyle()
	styles.Footer = lipgloss.NewStyle().Faint(true)
	styles.Header = lipgloss.NewStyle().Bold(true)
	styles.TableHeader = lipgloss.NewStyle().Bold(true)
	styles.TableCell = lipgloss.NewStyle()
	styles.TableSelected = lipgloss.NewStyle().Reverse(true)
	styles.DetailBorder = lipgloss.NewStyle()
	styles.DetailTitle = lipgloss.NewStyle().Bold(true)
	styles.DetailLabel = lipgloss.NewStyle().Faint(true)
	styles.DetailValue = lipgloss.NewStyle()
	styles.HelpBorder = lipgloss.NewStyle()
	styles.HelpText = lipgloss.NewStyle()
	return &styles
}

func styleWidth(text string) int {
	return lipgloss.Width(text)
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(text, width, "")
}

func masterTableStyles(styles *Styles) *table.Styles {
	value := table.Styles{
		Header:   styles.TableHeader,
		Cell:     styles.TableCell,
		Selected: styles.TableSelected,
	}
	return &value
}

const screenMargin = 1

func padRight(text string, width int) string {
	if padding := width - styleWidth(text); padding > 0 {
		return text + spaces(padding)
	}
	return text
}

func spaces(count int) string {
	return strings.Repeat(" ", max(count, 0))
}
