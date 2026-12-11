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

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

const (
	masterTableFieldWidth    = 26
	masterTableMinValueWidth = 8
	masterTableCellPadding   = 4
	masterTableMinWidth      = 8
)

type masterTable struct {
	table table.Model
	refs  []*fieldRef
	start int
}

func tableColumnWidths(width int) (int, int) {
	inner := max(width-masterTableCellPadding, 2)
	field := min(masterTableFieldWidth, max(inner-masterTableMinValueWidth, 1))
	value := inner - field
	return field, value
}

func masterTableKeyMap() table.KeyMap {
	return table.KeyMap{
		LineUp: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑", "up"),
		),
		LineDown: key.NewBinding(
			key.WithKeys("down"),
			key.WithHelp("↓", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdn", "page down"),
		),
		HalfPageUp: key.NewBinding(
			key.WithKeys("ctrl+u"),
			key.WithHelp("ctrl+u", "half page up"),
		),
		HalfPageDown: key.NewBinding(
			key.WithKeys("ctrl+d"),
			key.WithHelp("ctrl+d", "half page down"),
		),
		GotoTop: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home", "top"),
		),
		GotoBottom: key.NewBinding(
			key.WithKeys("end"),
			key.WithHelp("end", "bottom"),
		),
	}
}

func newMasterTable(tab model.Tab, selection model.Selection, width, height int, styles *table.Styles) *masterTable {
	width = max(width, masterTableMinWidth)
	fieldWidth, valueWidth := tableColumnWidths(width)
	rows := make([]table.Row, 0, len(tab.Frames)*2)
	refs := make([]*fieldRef, 0, len(tab.Frames)*2)
	for _, frame := range tab.Frames {
		if !render.SelectedFrame(frame, selection) {
			continue
		}
		rows = append(rows, table.Row{
			"── " + frame.Name,
			strings.Repeat("─", valueWidth),
		})
		refs = append(refs, nil)
		for _, label := range frame.Labels {
			rows = append(rows, table.Row{
				label.Name,
				render.ValueText(label.Value),
			})
			reference := fieldRef{
				Tab:     tab.Name,
				Section: frame.Name,
				Label:   label.Name,
			}
			refs = append(refs, &reference)
		}
	}
	master := &masterTable{
		refs: refs,
	}
	master.table = table.New(
		table.WithColumns([]table.Column{
			{
				Title: "Field",
				Width: fieldWidth,
			},
			{
				Title: "Value",
				Width: valueWidth,
			},
		}),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithWidth(width),
		table.WithHeight(height),
		table.WithStyles(*styles),
		table.WithKeyMap(masterTableKeyMap()),
	)
	master.settle()
	return master
}

func (t *masterTable) move(delta int) {
	if len(t.refs) == 0 || delta == 0 {
		return
	}
	current := t.table.Cursor()
	for step := 1; step <= len(t.refs); step++ {
		next := current + step*delta
		if next < 0 || next >= len(t.refs) {
			return
		}
		if t.refs[next] != nil {
			t.table.SetCursor(next)
			t.syncStart()
			return
		}
	}
}

func (t *masterTable) page(delta int) {
	if len(t.refs) == 0 || delta == 0 {
		return
	}
	step := max(t.table.Height(), 1)
	target := t.table.Cursor() + delta*step
	target = min(max(target, 0), len(t.refs)-1)
	if index := t.selectable(target, delta); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
		return
	}
	if index := t.selectable(target, -delta); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
	}
}

func (t *masterTable) top() {
	if index := t.selectable(0, 1); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
	}
}

func (t *masterTable) bottom() {
	if index := t.selectable(len(t.refs)-1, -1); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
	}
}

func (t *masterTable) selectable(start, delta int) int {
	for index := start; index >= 0 && index < len(t.refs); index += delta {
		if t.refs[index] != nil {
			return index
		}
	}
	return -1
}

func (t *masterTable) settle() {
	if len(t.refs) == 0 {
		return
	}
	if t.refs[t.table.Cursor()] != nil {
		return
	}
	if index := t.selectable(t.table.Cursor(), 1); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
		return
	}
	if index := t.selectable(t.table.Cursor(), -1); index >= 0 {
		t.table.SetCursor(index)
		t.syncStart()
	}
}

func (t *masterTable) selectedRef() *fieldRef {
	index := t.table.Cursor()
	if index < 0 || index >= len(t.refs) {
		return nil
	}
	return t.refs[index]
}

func (t *masterTable) View() string {
	return t.table.View()
}

func (t *masterTable) rowCount() int {
	return len(t.refs)
}

func (t *masterTable) selectedKey() string {
	reference := t.selectedRef()
	if reference == nil {
		return ""
	}
	return reference.key()
}

func (t *masterTable) selectKey(key string) bool {
	for index, reference := range t.refs {
		if reference != nil && reference.key() == key {
			t.table.SetCursor(index)
			t.syncStart()
			return true
		}
	}
	return false
}

func (t *masterTable) rowAt(offset int) int {
	if len(t.refs) == 0 {
		return -1
	}
	index := t.start + offset
	index = min(max(index, 0), len(t.refs)-1)
	if index := t.selectable(index, 1); index >= 0 {
		return index
	}
	return t.selectable(index, -1)
}

func (t *masterTable) syncStart() {
	height := t.table.Height()
	if height <= 0 || len(t.refs) == 0 {
		t.start = 0
		return
	}
	cursor := t.table.Cursor()
	t.start = min(max(cursor-height+1, 0), max(len(t.refs)-height, 0))
}
