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

package html

import (
	_ "embed"
	"html/template"
	"io"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
)

type Report struct {
	Data      *model.Data
	Selection model.Selection
}

func New(d *model.Data) *Report {
	return &Report{
		Data: d,
	}
}

func (r *Report) Fprint(w io.Writer) error {
	return reportTemplate.Execute(w, r.view())
}

type tabView struct {
	Name   string
	Frames []frameView
}

type frameView struct {
	Name   string
	Labels []labelView
}

type labelView struct {
	Name  string
	Value string
	State string
}

func (r *Report) view() []tabView {
	tabs := make([]tabView, 0, len(model.OrderedTabs(r.Data)))
	for _, tab := range model.OrderedTabs(r.Data) {
		view := tabView{
			Name: tab.Name,
		}
		for _, frame := range tab.Frames {
			if !render.SelectedFrame(frame, r.Selection) {
				continue
			}
			block := frameView{
				Name: frame.Name,
			}
			for _, label := range frame.Labels {
				block.Labels = append(block.Labels, labelView{
					Name:  label.Name,
					Value: render.ValueText(label.Value),
					State: label.Value.State.String(),
				})
			}
			view.Frames = append(view.Frames, block)
		}
		tabs = append(tabs, view)
	}
	return tabs
}

//go:embed template.html
var reportTemplateSource string

var reportTemplate = template.Must(template.New("report").Parse(reportTemplateSource))
