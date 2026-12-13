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

package model_test

import (
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

func selectionData() *model.Data {
	return &model.Data{
		Tabs: []model.Tab{
			{
				Name: "CPU",
				Frames: []model.Frame{
					model.CPUTypeFrame(0, "P-core", nil),
					model.CPUTypeFrame(1, "E-core", nil),
					{
						Name:  "Core 0",
						Index: 0,
						Kind:  model.KindCore,
					},
					{
						Name:  "Core 1",
						Index: 1,
						Kind:  model.KindCore,
					},
				},
			},
			{
				Name: "Memory",
				Frames: []model.Frame{
					model.DIMMFrame(0, nil),
					model.DIMMFrame(1, nil),
				},
			},
			{
				Name: "Graphics",
				Frames: []model.Frame{
					model.CardFrame(0, nil),
				},
			},
		},
	}
}

func TestClampSelectionKeepsValidIndices(t *testing.T) {
	selection, warnings := model.ClampSelection(selectionData(), model.Selection{
		Type:  1,
		Core:  1,
		Stick: 1,
		GPU:   0,
	})
	if len(warnings) != 0 {
		t.Fatalf("warnings = %q", warnings)
	}
	if selection.Type != 1 || selection.Core != 1 || selection.Stick != 1 || selection.GPU != 0 {
		t.Fatalf("selection = %+v", selection)
	}
}

func TestClampSelectionResetsOutOfRange(t *testing.T) {
	selection, warnings := model.ClampSelection(selectionData(), model.Selection{
		Type:  7,
		Core:  9,
		Stick: 99,
		GPU:   5,
	})
	want := model.Selection{
		Type:  model.AllFrames,
		Core:  model.AllFrames,
		Stick: model.AllFrames,
		GPU:   model.AllFrames,
	}
	if selection != want {
		t.Fatalf("selection = %+v", selection)
	}
	if len(warnings) != 4 {
		t.Fatalf("warnings = %q", warnings)
	}
	joined := strings.Join(warnings, "\n")
	for _, want := range []string{
		"--type",
		"--core",
		"--stick",
		"--gpu",
		"(99)",
		"maximum",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings missing %q:\n%s", want, joined)
		}
	}
}

func TestClampSelectionKeepsAll(t *testing.T) {
	selection, warnings := model.ClampSelection(selectionData(), model.Selection{
		Type:  model.AllFrames,
		Core:  model.AllFrames,
		Stick: model.AllFrames,
		GPU:   model.AllFrames,
	})
	if len(warnings) != 0 {
		t.Fatalf("warnings = %q", warnings)
	}
	want := model.Selection{
		Type:  model.AllFrames,
		Core:  model.AllFrames,
		Stick: model.AllFrames,
		GPU:   model.AllFrames,
	}
	if selection != want {
		t.Fatalf("selection = %+v", selection)
	}
}

func TestClampSelectionLeavesUninitialisedCore(t *testing.T) {
	data := selectionData()
	data.Tabs[0].Frames = data.Tabs[0].Frames[:2]
	selection, warnings := model.ClampSelection(data, model.Selection{
		Core: 9,
	})
	if selection.Core != 9 {
		t.Fatalf("core = %d, want 9", selection.Core)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %q", warnings)
	}
}

func TestClampSelectionWarnsOnEmptyKind(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			{
				Name: "Memory",
				Frames: []model.Frame{
					model.DIMMFrame(0, nil),
				},
			},
		},
	}
	selection, warnings := model.ClampSelection(data, model.Selection{
		GPU: 1,
	})
	if selection.GPU != model.AllFrames {
		t.Fatalf("gpu = %d, want %d", selection.GPU, model.AllFrames)
	}
	found := false
	for _, warning := range warnings {
		if strings.Contains(warning, "--gpu") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings = %q", warnings)
	}
}
