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

package render

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/refansa/whatchamacallit/internal/model"
)

type Row struct {
	Label string
	Value model.Value
}

type Section struct {
	Title string
	Rows  []Row
}

type Table struct {
	Sections []Section
	NoColor  bool
}

func NewTable(d *model.Data) *Table {
	table := &Table{}
	for _, tab := range d.Tabs {
		if tab.Hidden {
			continue
		}
		for _, frame := range tab.Frames {
			if !SelectedFrame(frame, d.Selection) {
				continue
			}
			section := Section{
				Title: tab.Name,
			}
			if frame.Name != "" && frame.Name != tab.Name {
				section.Title = tab.Name + ": " + frame.Name
			}
			for _, label := range frame.Labels {
				section.Rows = append(section.Rows, Row{
					Label: label.Name,
					Value: label.Value,
				})
			}
			table.Sections = append(table.Sections, section)
		}
	}
	return table
}

func (t *Table) Print() {
	t.Fprint(os.Stdout)
}

func (t *Table) Fprint(w io.Writer) {
	for i, sec := range t.Sections {
		if i > 0 {
			fmt.Fprintln(w)
		}
		t.fprintSection(w, sec)
	}
}

const (
	cellPad     = 2
	cellGap     = 2
	titleLead   = 2
	titleFollow = 1
)

type boxDims struct {
	label int
	value int
	inner int
}

func (t *Table) measure(s Section) boxDims {
	d := boxDims{}
	for _, row := range s.Rows {
		d.label = max(d.label, textWidth(row.Label))
		d.value = max(d.value, t.valueWidth(row.Value))
	}
	d.inner = max(
		rowWidth(d),
		textWidth(s.Title)+titleLead+titleFollow,
	)
	return d
}

func rowWidth(d boxDims) int {
	return d.label + d.value + 2*cellPad + cellGap
}

func (t *Table) fprintSection(w io.Writer, s Section) {
	d := t.measure(s)
	fmt.Fprintln(w, t.topLine(s.Title, d))
	for _, row := range s.Rows {
		fmt.Fprintln(w, t.rowLine(row, d))
	}
	fmt.Fprintln(w, t.bottomLine(d))
}

func (t *Table) topLine(title string, d boxDims) string {
	fill := d.inner - textWidth(title) - titleLead - titleFollow
	return t.border("╭─") + " " + t.heading(title) + " " +
		t.border(strings.Repeat("─", fill)+"╮")
}

func (t *Table) rowLine(row Row, d boxDims) string {
	return t.border("│") +
		spaces(cellPad) +
		t.muted(row.Label) + spaces(d.label-textWidth(row.Label)) +
		spaces(cellGap) +
		t.formatValue(row.Value) + spaces(d.value-t.valueWidth(row.Value)) +
		spaces(d.inner-rowWidth(d)) +
		spaces(cellPad) +
		t.border("│")
}

func (t *Table) bottomLine(d boxDims) string {
	return t.border("╰" + strings.Repeat("─", d.inner) + "╯")
}

func textWidth(s string) int {
	return utf8.RuneCountInString(s)
}

func spaces(n int) string {
	return strings.Repeat(" ", max(n, 0))
}

func (t *Table) valueWidth(v model.Value) int {
	switch v.State {
	case model.StateUnavailable:
		return 1
	case model.StateUnknown:
		return 1
	default:
		if v.Kind == model.KindFlag {
			return textWidth(v.Text)
		}
		return utf8.RuneCountInString(v.Text)
	}
}

func (t *Table) border(s string) string {
	if t.NoColor {
		return s
	}
	return ansiDim + s + ansiReset
}

func (t *Table) heading(s string) string {
	if t.NoColor {
		return s
	}
	return ansiBold + ansiCyan + s + ansiReset
}

func (t *Table) muted(s string) string {
	if t.NoColor {
		return s
	}
	return ansiDim + s + ansiReset
}

func (t *Table) formatValue(v model.Value) string {
	switch v.State {
	case model.StateUnavailable:
		return "—"
	case model.StateUnknown:
		return "?"
	default:
		if v.Kind == model.KindFlag {
			return t.formatFlag(v.FlagOn())
		}
		return v.Text
	}
}

func (t *Table) formatFlag(on bool) string {
	text := "no"
	if on {
		text = "yes"
	}
	if t.NoColor {
		return text
	}
	if on {
		return ansiGreen + text + ansiReset
	}
	return ansiRed + text + ansiReset
}
