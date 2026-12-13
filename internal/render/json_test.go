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
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/testutil"
)

type reportTab struct {
	Tab    string `json:"tab"`
	Frames []struct {
		Frame  string `json:"frame"`
		Labels []struct {
			Label string `json:"label"`
			Value string `json:"value"`
			State string `json:"state"`
		} `json:"labels"`
	} `json:"frames"`
}

func jsonOutput(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer
	if err := render.NewJSON(fixture()).Fprint(&buf); err != nil {
		t.Fatalf("render JSON: %v", err)
	}
	return buf.Bytes()
}

func TestJSONGolden(t *testing.T) {
	testutil.AssertGolden(t, jsonOutput(t), filepath.Join("testdata", "golden", "report.json"))
}

func TestJSONCarriesExplicitNames(t *testing.T) {
	var tabs []reportTab
	if err := json.Unmarshal(jsonOutput(t), &tabs); err != nil {
		t.Fatalf("parse JSON: %v", err)
	}
	if len(tabs) != 9 {
		t.Fatalf("tabs = %d, want 9", len(tabs))
	}
	if tabs[0].Tab != "CPU" || tabs[8].Tab != "User" {
		t.Fatalf("tabs = %q ... %q", tabs[0].Tab, tabs[8].Tab)
	}

	want := map[string]string{
		"Machine Hostname":    "unknown",
		"HVCI (Windows Only)": "unavailable",
		"UEFI Boot":           "known",
	}
	for _, label := range tabs[4].Frames[0].Labels {
		state, ok := want[label.Label]
		if !ok {
			continue
		}
		if label.State != state {
			t.Errorf("%s state = %q, want %q", label.Label, label.State, state)
		}
	}
}

func TestJSONHonoursSelection(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name: "Memory",
				Frames: []model.Frame{
					model.DIMMFrame(0, nil),
					model.DIMMFrame(1, nil),
				},
			},
		},
	}
	writer := render.NewJSON(data)
	writer.Selection = model.Selection{
		Stick: 1,
	}

	var buf bytes.Buffer
	if err := writer.Fprint(&buf); err != nil {
		t.Fatalf("render JSON: %v", err)
	}
	var tabs []reportTab
	if err := json.Unmarshal(buf.Bytes(), &tabs); err != nil {
		t.Fatalf("parse JSON: %v", err)
	}
	for _, tab := range tabs {
		if tab.Tab != "Memory" {
			continue
		}
		if len(tab.Frames) != 1 || tab.Frames[0].Frame != "Stick 1" {
			t.Fatalf("frames = %+v", tab.Frames)
		}
		return
	}
	t.Fatal("Memory tab missing")
}

func TestJSONSkipsHiddenTabs(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name:   "Graphics",
				Hidden: true,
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
	if err := render.NewJSON(data).Fprint(&buffer); err != nil {
		t.Fatal(err)
	}
	text := buffer.String()
	if strings.Contains(text, "Graphics") {
		t.Errorf("hidden tab rendered:\n%s", text)
	}
	if !strings.Contains(text, "Hostname") {
		t.Errorf("visible tab missing:\n%s", text)
	}
}
