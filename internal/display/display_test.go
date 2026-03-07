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

package display_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/display"
)

func TestTable_Fprint_RendersTitle(t *testing.T) {
	table := &display.Table{
		NoColor: true,
		Sections: []display.Section{
			{Title: "My Section", Rows: []display.Row{{Label: "key", Value: "value"}}},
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
	table := &display.Table{
		NoColor: true,
		Sections: []display.Section{
			{Title: "S", Rows: []display.Row{{Label: "Hostname", Value: "myhost"}}},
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
	table := &display.Table{
		NoColor:  true,
		Sections: []display.Section{{Title: "S", Rows: []display.Row{{Label: "Flag", Value: true}}}},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "yes") {
		t.Error("true bool should render as 'yes' in NoColor mode")
	}
}

func TestTable_Fprint_RendersBoolFalse(t *testing.T) {
	table := &display.Table{
		NoColor:  true,
		Sections: []display.Section{{Title: "S", Rows: []display.Row{{Label: "Flag", Value: false}}}},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "no") {
		t.Error("false bool should render as 'no' in NoColor mode")
	}
}

func TestTable_Fprint_BlankLineBetweenSections(t *testing.T) {
	table := &display.Table{
		NoColor: true,
		Sections: []display.Section{
			{Title: "A", Rows: []display.Row{{Label: "x", Value: "1"}}},
			{Title: "B", Rows: []display.Row{{Label: "y", Value: "2"}}},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)

	if !strings.Contains(buf.String(), "\n\n") {
		t.Error("expected a blank line between sections")
	}
}

func TestTable_Fprint_LabelsAligned(t *testing.T) {
	table := &display.Table{
		NoColor: true,
		Sections: []display.Section{
			{
				Title: "S",
				Rows: []display.Row{
					{Label: "Short", Value: "XVAL"},
					{Label: "Much Longer Label", Value: "YVAL"},
				},
			},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")

	var dataLines []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "Short") || strings.HasPrefix(trimmed, "Much") {
			dataLines = append(dataLines, l)
		}
	}
	if len(dataLines) != 2 {
		t.Fatalf("expected 2 data lines, got %d", len(dataLines))
	}

	shortValueIdx := strings.Index(dataLines[0], "XVAL")
	longValueIdx := strings.Index(dataLines[1], "YVAL")
	if shortValueIdx != longValueIdx {
		t.Errorf("values are not aligned: 'XVAL' at col %d, 'YVAL' at col %d", shortValueIdx, longValueIdx)
	}
}

func TestTable_Fprint_SeparatorWidthMatchesLongestLabel(t *testing.T) {
	label := "A Very Long Label Here"
	table := &display.Table{
		NoColor: true,
		Sections: []display.Section{
			{Title: "S", Rows: []display.Row{{Label: label, Value: "v"}}},
		},
	}

	var buf bytes.Buffer
	table.Fprint(&buf)
	output := buf.String()

	// Separator should be at least as long as the label
	expectedSep := strings.Repeat("─", len(label)+4)
	if !strings.Contains(output, expectedSep) {
		t.Errorf("separator should contain %q", expectedSep)
	}
}
