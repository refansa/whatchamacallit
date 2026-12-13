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

package render_test

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

func sample() *model.Data {
	return &model.Data{
		Tabs: []model.Tab{
			{
				Name: "System",
				Frames: []model.Frame{
					{
						Name: "System",
						Labels: []model.Label{
							{
								Name:  "Operating System Platform",
								Value: model.Known("linux"),
							},
							{
								Name:  "Secure Boot",
								Value: model.KnownFlag(true),
							},
							{
								Name:  "HVCI",
								Value: model.KnownFlag(false),
							},
						},
					},
				},
			},
			{
				Name: "User",
				Frames: []model.Frame{
					{
						Name: "User",
						Labels: []model.Label{
							{
								Name:  "Username",
								Value: model.Known("jdoe"),
							},
						},
					},
				},
			},
		},
	}
}

func TestTableMapsTabsToSectionsInOrder(t *testing.T) {
	table := render.NewTable(sample())

	if len(table.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(table.Sections))
	}
	if table.Sections[0].Title != "System" || table.Sections[1].Title != "User" {
		t.Fatalf("titles = %q, %q", table.Sections[0].Title, table.Sections[1].Title)
	}
	if got := len(table.Sections[0].Rows); got != 3 {
		t.Fatalf("system rows = %d, want 3", got)
	}
}

func TestTableRendersFlagsAsColoredWords(t *testing.T) {
	var buf bytes.Buffer
	render.NewTable(sample()).Fprint(&buf)
	out := buf.String()

	if !strings.Contains(out, "yes") || !strings.Contains(out, "no") {
		t.Fatalf("flag words missing from output:\n%s", out)
	}
	if !strings.Contains(out, "\033[32m") || !strings.Contains(out, "\033[31m") {
		t.Fatalf("flag colours missing from output:\n%s", out)
	}
	if strings.Contains(out, "\u2713") || strings.Contains(out, "\u2717") {
		t.Fatalf("output should carry no ambiguous-width symbols:\n%s", out)
	}
}

func TestTableRendersFlagsAsWordsWhenPlain(t *testing.T) {
	table := render.NewTable(sample())
	table.NoColor = true

	var buf bytes.Buffer
	table.Fprint(&buf)
	out := buf.String()

	if !strings.Contains(out, "yes") || !strings.Contains(out, "no") {
		t.Fatalf("flag words missing from plain output:\n%s", out)
	}
	if strings.Contains(out, "\u2713") || strings.Contains(out, "\u2717") {
		t.Fatalf("plain output should carry no symbols:\n%s", out)
	}
}

func TestTableRendersFailureStatesDistinctly(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name: "T",
				Frames: []model.Frame{
					{
						Name: "T",
						Labels: []model.Label{
							{
								Name:  "Known",
								Value: model.Known("v"),
							},
							{
								Name:  "Unknown",
								Value: model.Unknown("read failed"),
							},
							{
								Name:  "Unavailable",
								Value: model.Unavailable("no source"),
							},
						},
					},
				},
			},
		},
	}

	table := render.NewTable(data)
	table.NoColor = true

	var buf bytes.Buffer
	table.Fprint(&buf)

	rows := dataRows(buf.String())
	if rows["Known"] != "v" {
		t.Errorf("Known = %q, want %q", rows["Known"], "v")
	}
	if rows["Unknown"] != "?" {
		t.Errorf("Unknown = %q, want a question mark", rows["Unknown"])
	}
	if rows["Unavailable"] != "—" {
		t.Errorf("Unavailable = %q, want a dash", rows["Unavailable"])
	}
}

func dataRows(out string) map[string]string {
	rows := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		body := strings.TrimSpace(line)
		body = strings.TrimPrefix(body, "│")
		body = strings.TrimSuffix(body, "│")
		body = strings.TrimSpace(body)
		if body == "" {
			continue
		}
		fields := strings.Fields(body)
		label := fields[0]
		rows[label] = strings.TrimSpace(strings.TrimPrefix(body, label))
	}
	return rows
}

func TestTableHandlesEmptyTree(t *testing.T) {
	table := render.NewTable(&model.Data{})
	if len(table.Sections) != 0 {
		t.Fatalf("empty model produced %d sections", len(table.Sections))
	}
	var buf bytes.Buffer
	table.Fprint(&buf)
	if buf.Len() != 0 {
		t.Fatalf("empty model printed %q", buf.String())
	}
}

func TestTable_Fprint_RendersTitle(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "My Section",
				Rows: []render.Row{
					{
						Label: "key",
						Value: model.Known("value"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)
	output := buf.String()

	if !strings.Contains(output, "My Section") {
		t.Error("output should contain the section title")
	}
}

func TestTable_Fprint_RendersLabelAndStringValue(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "S",
				Rows: []render.Row{
					{
						Label: "Hostname",
						Value: model.Known("myhost"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)
	output := buf.String()

	if !strings.Contains(output, "Hostname") {
		t.Error("output should contain the label")
	}
	if !strings.Contains(output, "myhost") {
		t.Error("output should contain the string value")
	}
}

func TestTable_Fprint_RendersBoolTrue(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "S",
				Rows: []render.Row{
					{
						Label: "Flag",
						Value: model.KnownFlag(true),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "yes") {
		t.Error("true flag should render as 'yes' in NoColor mode")
	}
}

func TestTable_Fprint_RendersBoolFalse(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "S",
				Rows: []render.Row{
					{
						Label: "Flag",
						Value: model.KnownFlag(false),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "no") {
		t.Error("false flag should render as 'no' in NoColor mode")
	}
}

func TestTable_Fprint_BlankLineBetweenSections(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "A",
				Rows: []render.Row{
					{
						Label: "x",
						Value: model.Known("1"),
					},
				},
			},
			{
				Title: "B",
				Rows: []render.Row{
					{
						Label: "y",
						Value: model.Known("2"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "\n\n") {
		t.Error("expected a blank line between sections")
	}
}

func TestTable_Fprint_LabelsAligned(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "S",
				Rows: []render.Row{
					{
						Label: "Short",
						Value: model.Known("XVAL"),
					},
					{
						Label: "Much Longer Label",
						Value: model.Known("YVAL"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	var lines []string
	for _, line := range strings.Split(buf.String(), "\n") {
		body := strings.TrimPrefix(strings.TrimSpace(line), "│")
		if strings.Contains(body, "XVAL") || strings.Contains(body, "YVAL") {
			lines = append(lines, body)
		}
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 data lines, got %d", len(lines))
	}
	shortIdx := strings.Index(lines[0], "XVAL")
	longIdx := strings.Index(lines[1], "YVAL")
	if shortIdx != longIdx {
		t.Errorf("values are not aligned: 'XVAL' at col %d, 'YVAL' at col %d", shortIdx, longIdx)
	}
}

func TestTable_Fprint_BoxLinesHaveEqualWidth(t *testing.T) {
	label := "A Very Long Label Here"
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "S",
				Rows: []render.Row{
					{
						Label: label,
						Value: model.Known("v"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 box lines, got %d", len(lines))
	}
	width := utf8.RuneCountInString(lines[0])
	for i, line := range lines {
		if got := utf8.RuneCountInString(line); got != width {
			t.Errorf("line %d width = %d, want %d", i, got, width)
		}
	}
	if !strings.HasPrefix(lines[2], "╰") || !strings.HasSuffix(lines[2], "╯") {
		t.Errorf("bottom border = %q", lines[2])
	}
}

func TestTable_Fprint_BoxWidthWithMixedValues(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "Mixed",
				Rows: []render.Row{
					{
						Label: "Long",
						Value: model.Known("a much longer value"),
					},
					{
						Label: "Flag on",
						Value: model.KnownFlag(true),
					},
					{
						Label: "Flag off",
						Value: model.KnownFlag(false),
					},
					{
						Label: "Empty",
						Value: model.Unknown("read failed"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	width := utf8.RuneCountInString(lines[0])
	for i, line := range lines {
		if got := utf8.RuneCountInString(line); got != width {
			t.Errorf("line %d width = %d, want %d: %q", i, got, width, line)
		}
	}
}

func TestSelectedFrameAll(t *testing.T) {
	frame := model.DIMMFrame(3, nil)
	all := model.Selection{
		Stick: model.AllFrames,
	}
	if !render.SelectedFrame(frame, all) {
		t.Fatal("all selection filtered a stick")
	}
	first := model.Selection{
		Stick: 0,
	}
	if render.SelectedFrame(frame, first) {
		t.Fatal("index selection kept another stick")
	}
}

func TestTableRendersSelectedFramesInOrder(t *testing.T) {
	data := &model.Data{
		Selection: model.Selection{
			Stick: 1,
			GPU:   1,
		},
		Tabs: []model.Tab{
			{
				Name: "Memory",
				Frames: []model.Frame{
					model.DIMMFrame(0, []model.Label{
						{
							Name:  "Size",
							Value: model.Known("16 GB"),
						},
					}),
					model.DIMMFrame(1, []model.Label{
						{
							Name:  "Size",
							Value: model.Known("8 GB"),
						},
					}),
				},
			},
			{
				Name: "Graphics",
				Frames: []model.Frame{
					model.CardFrame(0, []model.Label{
						{
							Name:  "Model",
							Value: model.Known("A750"),
						},
					}),
					model.CardFrame(1, []model.Label{
						{
							Name:  "Model",
							Value: model.Known("B580"),
						},
					}),
				},
			},
		},
	}

	table := render.NewTable(data)
	table.NoColor = true

	var buf bytes.Buffer
	table.Fprint(&buf)
	out := buf.String()

	previous := -1
	for _, heading := range []string{
		"Memory: Stick 1",
		"Graphics: Card 1",
	} {
		index := strings.Index(out, heading)
		if index < 0 {
			t.Fatalf("heading %q missing from output:\n%s", heading, out)
		}
		if index < previous {
			t.Fatalf("heading %q out of order", heading)
		}
		previous = index
	}
	for _, hidden := range []string{
		"Memory: Stick 0",
		"Graphics: Card 0",
	} {
		if strings.Contains(out, hidden) {
			t.Fatalf("unselected frame %q rendered:\n%s", hidden, out)
		}
	}
	if !strings.Contains(out, "\n\n") {
		t.Fatalf("frames should be separated by a blank line:\n%s", out)
	}
}

func TestTableSkipsTabWithoutFrames(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name: "Empty",
			},
		},
	}

	table := render.NewTable(data)
	table.NoColor = true

	var buf bytes.Buffer
	table.Fprint(&buf)
	if buf.Len() != 0 {
		t.Fatalf("frameless tab printed %q", buf.String())
	}
}

func TestTable_TitleWiderThanRowsKeepsBordersAligned(t *testing.T) {
	table := &render.Table{
		NoColor: true,
		Sections: []render.Section{
			{
				Title: "CPU: Count",
				Rows: []render.Row{
					{
						Label: "Cores",
						Value: model.Known("4"),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d", len(lines))
	}
	width := utf8.RuneCountInString(lines[0])
	for index, line := range lines {
		if got := utf8.RuneCountInString(line); got != width {
			t.Errorf("line %d width = %d, want %d: %q", index, got, width, line)
		}
	}
}

func TestTableSkipsHiddenTabs(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name:   "Graphics",
				Hidden: true,
				Frames: []model.Frame{
					{
						Name: "Card 0",
						Labels: []model.Label{
							{
								Name:  "Bus",
								Value: model.Known("0000:00:02.0"),
							},
						},
					},
				},
			},
			{
				Name: "System",
				Frames: []model.Frame{
					{
						Name: "System",
						Labels: []model.Label{
							{
								Name:  "Hostname",
								Value: model.Known("box"),
							},
						},
					},
				},
			},
		},
	}
	var buffer bytes.Buffer
	render.NewTable(data).Fprint(&buffer)
	text := buffer.String()
	if strings.Contains(text, "Graphics") || strings.Contains(text, "Card 0") {
		t.Errorf("hidden tab rendered:\n%s", text)
	}
	if !strings.Contains(text, "Hostname") {
		t.Errorf("visible tab missing:\n%s", text)
	}
}
