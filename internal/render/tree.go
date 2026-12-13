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
	"fmt"
	"io"
	"os"

	"github.com/refansa/whatchamacallit/internal/model"
)

type Tree struct {
	Tabs      []model.Tab
	NoColor   bool
	Selection model.Selection
}

func NewTree(d *model.Data) *Tree {
	return &Tree{
		Tabs: model.OrderedTabs(d),
	}
}

func (t *Tree) Print() {
	t.Fprint(os.Stdout)
}

func (t *Tree) Fprint(w io.Writer) {
	for _, tab := range t.Tabs {
		fmt.Fprintln(w, "  "+t.mark(">>>>>>>>>> "+tab.Name+" <<<<<<<<<<"))
		fmt.Fprintln(w)
		for _, frame := range tab.Frames {
			if !SelectedFrame(frame, t.Selection) {
				continue
			}
			fmt.Fprintln(w, "\t"+t.mark("***** "+frame.Name+" *****"))
			for _, label := range frame.Labels {
				fmt.Fprintf(w, "%16s: %s\n", label.Name, ValueText(label.Value))
			}
		}
		fmt.Fprintln(w)
	}
}

func (t *Tree) mark(s string) string {
	if t.NoColor {
		return s
	}
	return ansiBoldBlue + s + ansiReset
}

func ValueText(v model.Value) string {
	switch v.State {
	case model.StateUnavailable:
		return "—"
	case model.StateUnknown:
		return "?"
	default:
		if v.Kind == model.KindFlag {
			if v.FlagOn() {
				return "yes"
			}
			return "no"
		}
		return v.Text
	}
}

func SelectedFrame(frame model.Frame, selection model.Selection) bool {
	switch frame.Kind {
	case model.KindCPUType:
		return selectsFrame(selection.Type, frame.Index)
	case model.KindCore:
		return selectsFrame(selection.Core, frame.Index)
	case model.KindDIMM:
		return selectsFrame(selection.Stick, frame.Index)
	case model.KindCard:
		return selectsFrame(selection.GPU, frame.Index)
	}
	return true
}

func selectsFrame(choice, index int) bool {
	return choice == model.AllFrames || choice == index
}
