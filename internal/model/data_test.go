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

func TestTreeShape(t *testing.T) {
	d := model.Data{
		Tabs: []model.Tab{
			{
				Name: "System",
				Frames: []model.Frame{
					{
						Name: "System",
						Labels: []model.Label{
							{
								Name:  "Hostname",
								Value: model.Known("host"),
							},
						},
					},
				},
			},
		},
	}
	if len(d.Tabs) != 1 || len(d.Tabs[0].Frames) != 1 || len(d.Tabs[0].Frames[0].Labels) != 1 {
		t.Fatal("tree shape did not survive construction")
	}
	if d.Tabs[0].Frames[0].Labels[0].Value.Text != "host" {
		t.Fatal("label value not readable at the leaf")
	}
}

func TestSelectionZeroValue(t *testing.T) {
	d := &model.Data{}

	if d.Selection != (model.Selection{}) {
		t.Fatalf("selection = %+v, want zero", d.Selection)
	}

	d.Selection.Stick = 1
	d.Selection.GPU = 2
	if d.Selection.Stick != 1 || d.Selection.GPU != 2 || d.Selection.Type != 0 || d.Selection.Core != 0 {
		t.Fatalf("selection = %+v", d.Selection)
	}
}
