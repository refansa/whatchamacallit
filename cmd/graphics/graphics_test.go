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

package graphics

import (
	"bytes"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/spf13/cobra"
)

func cardTab() model.Tab {
	return model.Tab{
		Name: "Graphics",
		Frames: []model.Frame{
			model.CardFrame(0, []model.Label{
				{
					Name:  "Bus",
					Value: model.Known("0000:00:02.0"),
				},
			}),
			model.CardFrame(1, []model.Label{
				{
					Name:  "Bus",
					Value: model.Known("0000:01:00.0"),
				},
			}),
		},
	}
}

func TestTableShowsOnlyTheSelectedCard(t *testing.T) {
	data := &model.Data{
		Tabs: []model.Tab{
			cardTab(),
		},
		Selection: model.Selection{
			GPU: 1,
		},
	}
	var buffer bytes.Buffer
	render.NewTable(data).Fprint(&buffer)
	text := buffer.String()
	if strings.Contains(text, "0000:00:02.0") {
		t.Errorf("unselected card rendered:\n%s", text)
	}
	if !strings.Contains(text, "0000:01:00.0") {
		t.Errorf("selected card missing:\n%s", text)
	}
}

func TestWriteTabExplainsAHiddenTab(t *testing.T) {
	command := &cobra.Command{}
	var buffer bytes.Buffer
	command.SetOut(&buffer)
	tab := model.Tab{
		Name:         "Graphics",
		Hidden:       true,
		HiddenReason: "no display adapter was found",
	}
	writeTab(command, tab, model.Selection{})
	text := buffer.String()
	if !strings.Contains(text, "the tab is empty because no display adapter was found") {
		t.Errorf("message = %q", text)
	}
	if strings.Contains(text, "╭") {
		t.Errorf("hidden tab rendered a table:\n%s", text)
	}
}
