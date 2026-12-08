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
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

func TestFrameSetReplacesExistingLabel(t *testing.T) {
	f := &model.Frame{
		Name: "F",
	}
	f.Set("x", model.Known("1"))
	f.Set("x", model.Known("2"))

	if len(f.Labels) != 1 {
		t.Fatalf("labels = %d, want 1", len(f.Labels))
	}
	if f.Labels[0].Value.Text != "2" {
		t.Errorf("value = %q, want 2", f.Labels[0].Value.Text)
	}
}

func TestFrameNaming(t *testing.T) {
	tests := []struct {
		name  string
		frame model.Frame
		want  string
		kind  model.FrameKind
		index int
	}{
		{
			"cpu type",
			model.CPUTypeFrame(0, "performance", nil),
			"#0 performance",
			model.KindCPUType,
			0,
		},
		{
			"second cpu type",
			model.CPUTypeFrame(1, "efficiency", nil),
			"#1 efficiency",
			model.KindCPUType,
			1,
		},
		{
			"first dimm",
			model.DIMMFrame(0, nil),
			"Stick 0",
			model.KindDIMM,
			0,
		},
		{
			"second dimm",
			model.DIMMFrame(1, nil),
			"Stick 1",
			model.KindDIMM,
			1,
		},
		{
			"first card",
			model.CardFrame(0, nil),
			"Card 0",
			model.KindCard,
			0,
		},
		{
			"second card",
			model.CardFrame(2, nil),
			"Card 2",
			model.KindCard,
			2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.frame.Name != tt.want {
				t.Errorf("Name = %q, want %q", tt.frame.Name, tt.want)
			}
			if tt.frame.Kind != tt.kind {
				t.Errorf("Kind = %q, want %q", tt.frame.Kind, tt.kind)
			}
			if tt.frame.Index != tt.index {
				t.Errorf("Index = %d, want %d", tt.frame.Index, tt.index)
			}
		})
	}
}

func TestFrameHelpersKeepLabels(t *testing.T) {
	labels := []model.Label{
		{
			Name:  "Size",
			Value: model.Known("16 GB"),
		},
	}
	frame := model.DIMMFrame(0, labels)

	if len(frame.Labels) != 1 || frame.Labels[0].Name != "Size" {
		t.Fatalf("labels not carried: %+v", frame.Labels)
	}
}
