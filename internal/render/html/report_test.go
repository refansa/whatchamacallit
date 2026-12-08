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

package html_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render/html"
)

var updateGolden = flag.Bool("update", false, "rewrite golden files")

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
	return data
}

func TestGolden(t *testing.T) {
	var buf bytes.Buffer
	if err := html.New(fixture()).Fprint(&buf); err != nil {
		t.Fatalf("render HTML: %v", err)
	}

	path := filepath.Join("testdata", "golden", "report.html")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("golden changed:\n--- got ---\n%s", buf.String())
	}
}

func TestSelectionHidesFrames(t *testing.T) {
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
	report := html.New(data)
	report.Selection = model.Selection{
		Stick: 1,
	}

	var buf bytes.Buffer
	if err := report.Fprint(&buf); err != nil {
		t.Fatalf("render HTML: %v", err)
	}
	if bytes.Contains(buf.Bytes(), []byte("Stick 0")) {
		t.Errorf("unselected stick rendered")
	}
	if !bytes.Contains(buf.Bytes(), []byte("Stick 1")) {
		t.Errorf("selected stick missing")
	}
}
