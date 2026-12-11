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

import "strings"

const shellTitle = "whatchamacallit"

func renderShellFrame(width, height int, header, body, footer string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := []string{
		shellTop(width),
		shellContentRow(width, header),
		shellSeparator(width),
	}
	bodyLines := strings.Split(body, "\n")
	bodyHeight := max(height-shellChromeRows, 0)
	for index := range bodyHeight {
		line := ""
		if index < len(bodyLines) {
			line = bodyLines[index]
		}
		lines = append(lines, shellContentRow(width, line))
	}
	lines = append(lines, shellContentRow(width, footer), shellBottom(width))
	return strings.Join(lines, "\n")
}

func shellTop(width int) string {
	prefix := "╭ " + shellTitle + " "
	fill := width - styleWidth(prefix) - 1
	if fill < 0 {
		return truncate(prefix+"╮", width)
	}
	return prefix + strings.Repeat("─", fill) + "╮"
}

func shellContentRow(width int, content string) string {
	inner := max(width-2*(shellBorderWidth+shellPaddingWidth), 0)
	return "│ " + padRight(truncate(content, inner), inner) + " │"
}

func shellSeparator(width int) string {
	inner := max(width-2*shellBorderWidth, 0)
	return "├" + strings.Repeat("─", inner) + "┤"
}

func shellBottom(width int) string {
	inner := max(width-2*shellBorderWidth, 0)
	return "╰" + strings.Repeat("─", inner) + "╯"
}
