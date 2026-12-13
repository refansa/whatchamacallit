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
	"encoding/json"
	"io"

	"github.com/refansa/whatchamacallit/internal/model"
)

type JSON struct {
	Tabs      []model.Tab
	Selection model.Selection
}

func NewJSON(d *model.Data) *JSON {
	return &JSON{
		Tabs: model.OrderedTabs(d),
	}
}

type jsonTab struct {
	Tab    string      `json:"tab"`
	Frames []jsonFrame `json:"frames"`
}

type jsonFrame struct {
	Frame  string      `json:"frame"`
	Labels []jsonLabel `json:"labels"`
}

type jsonLabel struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

func (j *JSON) Fprint(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(j.mirror())
}

func (j *JSON) mirror() []jsonTab {
	tabs := make([]jsonTab, 0, len(j.Tabs))
	for _, tab := range j.Tabs {
		frames := make([]jsonFrame, 0, len(tab.Frames))
		for _, frame := range tab.Frames {
			if !SelectedFrame(frame, j.Selection) {
				continue
			}
			labels := make([]jsonLabel, 0, len(frame.Labels))
			for _, label := range frame.Labels {
				labels = append(labels, jsonLabel{
					Label:  label.Name,
					Value:  label.Value.Text,
					State:  label.Value.State.String(),
					Detail: label.Value.Detail,
				})
			}
			frames = append(frames, jsonFrame{
				Frame:  frame.Name,
				Labels: labels,
			})
		}
		tabs = append(tabs, jsonTab{
			Tab:    tab.Name,
			Frames: frames,
		})
	}
	return tabs
}
