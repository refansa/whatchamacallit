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
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/testutil"
)

func fixture() *model.Data {
	data := &model.Data{}

	processor := data.Tab("CPU").Frame("Processor")
	processor.Set("Vendor", model.Known("GenuineIntel"))
	processor.Set("Instructions", model.Known("MMX (+), SSE, SSE2"))

	system := data.Tab("System").Frame("System")
	system.Set("Operating System Platform", model.Known("linux"))
	system.Set("Machine Hostname", model.Unknown("hostname unavailable"))
	system.Set("UEFI Boot", model.KnownFlag(true))
	system.Set("Secure Boot", model.KnownFlag(false))
	system.Set("HVCI (Windows Only)", model.Unavailable("only on Windows"))

	user := data.Tab("User").Frame("User")
	user.Set("Username", model.Known("user"))
	return data
}

func treeOutput() []byte {
	var buf bytes.Buffer
	tree := render.NewTree(fixture())
	tree.NoColor = true
	tree.Fprint(&buf)
	return buf.Bytes()
}

func TestTreeGolden(t *testing.T) {
	testutil.AssertGolden(t, treeOutput(), filepath.Join("testdata", "golden", "dump.txt"))
}

func TestTreeKeepsTheEightTabsInOrder(t *testing.T) {
	var buf bytes.Buffer
	tree := render.NewTree(&model.Data{})
	tree.NoColor = true
	tree.Fprint(&buf)

	out := buf.String()
	previous := -1
	for _, name := range []string{
		"CPU",
		"Caches",
		"Motherboard",
		"Memory",
		"System",
		"Graphics",
		"Bench",
		"About",
	} {
		heading := "  >>>>>>>>>> " + name + " <<<<<<<<<<"
		index := strings.Index(out, heading)
		if index < 0 {
			t.Fatalf("missing heading %q", heading)
		}
		if index < previous {
			t.Fatalf("heading %q out of order", heading)
		}
		previous = index
	}
}

func TestUnknownRendersQuestionMark(t *testing.T) {
	out := string(treeOutput())
	if !strings.Contains(out, "Machine Hostname: ?\n") {
		t.Errorf("unknown label should print a question mark:\n%s", out)
	}
	if !strings.Contains(out, "HVCI (Windows Only): —\n") {
		t.Errorf("unavailable label should print a dash:\n%s", out)
	}
	if !strings.Contains(out, "UEFI Boot: yes\n") || !strings.Contains(out, "Secure Boot: no\n") {
		t.Errorf("flags should render as yes and no:\n%s", out)
	}
}

func TestTreeColoursUnlessDisabled(t *testing.T) {
	var colored bytes.Buffer
	render.NewTree(fixture()).Fprint(&colored)
	if !strings.Contains(colored.String(), "\033[1;34m>>>>>>>>>> CPU <<<<<<<<<<\033[0m") {
		t.Errorf("default tree should colour headings")
	}
}

func TestTreeHonoursSelection(t *testing.T) {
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
	tree := render.NewTree(data)
	tree.NoColor = true
	tree.Selection = model.Selection{
		Stick: 1,
	}

	var buf bytes.Buffer
	tree.Fprint(&buf)
	out := buf.String()
	if !strings.Contains(out, "***** Stick 1 *****") {
		t.Errorf("selected stick missing:\n%s", out)
	}
	if strings.Contains(out, "***** Stick 0 *****") {
		t.Errorf("unselected stick rendered:\n%s", out)
	}
}

func TestTreeSkipsHiddenTabs(t *testing.T) {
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
	render.NewTree(data).Fprint(&buffer)
	text := buffer.String()
	if strings.Contains(text, "Graphics") {
		t.Errorf("hidden tab rendered:\n%s", text)
	}
	if !strings.Contains(text, "Hostname") {
		t.Errorf("visible tab missing:\n%s", text)
	}
}
