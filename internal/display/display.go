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

// display renders labeled data sections to a terminal with optional ANSI styling.
package display

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ANSI escape codes for terminal styling.
const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
	ansiCyan  = "\033[36m"
)

// Row is a label-value pair within a section. Value may be any type;
// bool values are rendered as ✓ / ✗.
type Row struct {
	Label string
	Value any
}

// Section groups rows under a heading.
type Section struct {
	Title string
	Rows  []Row
}

// Table holds one or more sections and renders them to a writer.
// Set NoColor to true to suppress ANSI escape codes (useful when
// piping output or running tests).
type Table struct {
	Sections []Section
	NoColor  bool
}

// Print renders the table to stdout.
func (t *Table) Print() {
	t.Fprint(os.Stdout)
}

// Fprint renders the table to w, with a blank line between sections.
func (t *Table) Fprint(w io.Writer) {
	for i, sec := range t.Sections {
		if i > 0 {
			fmt.Fprintln(w)
		}
		t.fprintSection(w, sec)
	}
}

func (t *Table) fprintSection(w io.Writer, s Section) {
	maxLen := 0
	for _, row := range s.Rows {
		if l := len(row.Label); l > maxLen {
			maxLen = l
		}
	}

	title := s.Title
	sep := strings.Repeat("─", maxLen+4)

	if !t.NoColor {
		title = ansiBold + ansiCyan + title + ansiReset
		sep = ansiDim + sep + ansiReset
	}

	fmt.Fprintf(w, "  %s\n", title)
	fmt.Fprintf(w, "  %s\n", sep)

	for _, row := range s.Rows {
		pad := strings.Repeat(" ", maxLen-len(row.Label)+2)
		label := row.Label
		if !t.NoColor {
			label = ansiDim + label + ansiReset
		}
		fmt.Fprintf(w, "  %s%s%s\n", label, pad, t.formatValue(row.Value))
	}
}

func (t *Table) formatValue(v any) string {
	val, ok := v.(bool)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	if val {
		if t.NoColor {
			return "yes"
		}
		return ansiGreen + "✓" + ansiReset
	}
	if t.NoColor {
		return "no"
	}
	return ansiRed + "✗" + ansiReset
}
