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
	"testing"

	"charm.land/bubbles/v2/table"
	"github.com/refansa/whatchamacallit/internal/model"
)

func tableData() *model.Data {
	data := &model.Data{}
	processor := data.Tab("CPU").Frame("Processor")
	processor.Set("Vendor", model.Known("GenuineIntel"))
	count := data.Tab("CPU").Frame("Count")
	count.Set("Cores", model.Known("8"))
	count.Set("Threads", model.Known("16"))
	return data
}

func masterTableTestStyles() *table.Styles {
	styles := table.DefaultStyles()
	return &styles
}

func TestMasterTableRows(t *testing.T) {
	master := newMasterTable(
		*tableData().Tab("CPU"),
		model.Selection{},
		52,
		10,
		masterTableTestStyles(),
	)
	if len(master.refs) != 5 {
		t.Fatalf("refs = %d", len(master.refs))
	}
	if len(master.table.Rows()) != 5 {
		t.Fatalf("rows = %d", len(master.table.Rows()))
	}
	if master.refs[0] != nil {
		t.Fatal("first section row is selectable")
	}
	selected := master.selectedRef()
	if selected == nil || selected.Label != "Vendor" {
		t.Fatalf("selected = %+v", selected)
	}
}

func TestMasterTableSkipsSections(t *testing.T) {
	master := newMasterTable(
		*tableData().Tab("CPU"),
		model.Selection{},
		52,
		10,
		masterTableTestStyles(),
	)
	master.move(1)
	if selected := master.selectedRef(); selected == nil || selected.Label != "Cores" {
		t.Fatalf("after down = %+v", selected)
	}
	master.move(1)
	if selected := master.selectedRef(); selected == nil || selected.Label != "Threads" {
		t.Fatalf("after down again = %+v", selected)
	}
	master.move(-1)
	if selected := master.selectedRef(); selected == nil || selected.Label != "Cores" {
		t.Fatalf("after up = %+v", selected)
	}
	master.top()
	if selected := master.selectedRef(); selected == nil || selected.Label != "Vendor" {
		t.Fatalf("after top = %+v", selected)
	}
	master.bottom()
	if selected := master.selectedRef(); selected == nil || selected.Label != "Threads" {
		t.Fatalf("after bottom = %+v", selected)
	}
}

func TestMasterTableSelectedFrame(t *testing.T) {
	data := &model.Data{}
	first := model.DIMMFrame(0, nil)
	first.Set("Size", model.Known("8 GB"))
	second := model.DIMMFrame(1, nil)
	second.Set("Size", model.Known("16 GB"))
	data.Tab("Memory").Frames = append(
		data.Tab("Memory").Frames,
		first,
		second,
	)
	selection := model.Selection{
		Stick: 1,
	}
	master := newMasterTable(
		*data.Tab("Memory"),
		selection,
		52,
		10,
		masterTableTestStyles(),
	)
	selected := master.selectedRef()
	if selected == nil || selected.Section != "Stick 1" {
		t.Fatalf("selected = %+v", selected)
	}
	for _, reference := range master.refs {
		if reference != nil && reference.Section == "Stick 0" {
			t.Fatal("unselected stick rendered")
		}
	}
}

func TestMasterTableShowsEveryFrameWhenAllSelected(t *testing.T) {
	data := &model.Data{}
	first := model.DIMMFrame(0, nil)
	first.Set("Size", model.Known("8 GB"))
	second := model.DIMMFrame(1, nil)
	second.Set("Size", model.Known("16 GB"))
	data.Tab("Memory").Frames = append(
		data.Tab("Memory").Frames,
		first,
		second,
	)
	selection := model.Selection{
		Stick: model.AllFrames,
	}
	master := newMasterTable(
		*data.Tab("Memory"),
		selection,
		52,
		10,
		masterTableTestStyles(),
	)
	sections := map[string]bool{}
	for _, reference := range master.refs {
		if reference != nil {
			sections[reference.Section] = true
		}
	}
	if !sections["Stick 0"] || !sections["Stick 1"] {
		t.Fatalf("sections = %v", sections)
	}
}

func TestMasterTableNarrowWidth(t *testing.T) {
	master := newMasterTable(
		*tableData().Tab("CPU"),
		model.Selection{},
		36,
		8,
		masterTableTestStyles(),
	)
	if master.table.Width() != 36 {
		t.Fatalf("width = %d", master.table.Width())
	}
}

func TestMasterTablePage(t *testing.T) {
	master := newMasterTable(
		*tableData().Tab("CPU"),
		model.Selection{},
		52,
		10,
		masterTableTestStyles(),
	)
	master.page(1)
	if selected := master.selectedRef(); selected == nil || selected.Label != "Threads" {
		t.Fatalf("after page = %+v", selected)
	}
}

func TestMasterTableWidth(t *testing.T) {
	master := newMasterTable(
		*tableData().Tab("CPU"),
		model.Selection{},
		52,
		10,
		masterTableTestStyles(),
	)
	if master.table.Width() != 52 {
		t.Fatalf("width = %d", master.table.Width())
	}
	if master.table.Height() != 9 {
		t.Fatalf("height = %d", master.table.Height())
	}
}

func TestTableColumnWidths(t *testing.T) {
	field, value := tableColumnWidths(52)
	if field != 26 || value != 22 {
		t.Fatalf("52: field=%d value=%d", field, value)
	}
	field, value = tableColumnWidths(36)
	if field != 24 || value != 8 {
		t.Fatalf("36: field=%d value=%d", field, value)
	}
}
