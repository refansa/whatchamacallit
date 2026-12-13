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

package diagnostics_test

import (
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/diagnostics"
	"github.com/refansa/whatchamacallit/internal/model"
)

func TestBannerKeepsProbeOrder(t *testing.T) {
	first := diagnostics.Banner()
	if second := diagnostics.Banner(); first != second {
		t.Fatalf("banner changed between runs:\n%s\n---\n%s", first, second)
	}
	names := []string{
		"pci.ids",
		"hwmon",
		"glxinfo",
		"vulkaninfo",
		"clinfo",
		"nvidia-smi",
		"privhelper",
		"privhelper-dmi",
	}
	last := -1
	for _, name := range names {
		index := strings.Index(first, "\n"+name)
		if index <= last {
			t.Fatalf("%s out of order in:\n%s", name, first)
		}
		last = index
	}
}

func TestDocumentScrubsHostnameAndKeepsStates(t *testing.T) {
	cfg := config.Default()
	data := &model.Data{}
	system := data.Tab("System").Frame("System")
	system.Labels = append(system.Labels, model.Label{
		Name:  "Hostname",
		Value: model.Known("secret-host"),
	})
	graphics := data.Tab("Graphics").Frame("Card 0")
	graphics.Labels = append(graphics.Labels, model.Label{
		Name:  "Model",
		Value: model.Unavailable("no adapter"),
	})
	document := diagnostics.Document(&cfg, data)
	if !strings.Contains(document, "Hostname: sensitive data [known] detail=hostname scrubbed for sharing") {
		t.Fatalf("hostname not scrubbed:\n%s", document)
	}
	if strings.Contains(document, "secret-host") {
		t.Fatal("raw hostname leaked into the document")
	}
	if !strings.Contains(document, "Model:  [unavailable] detail=no adapter") {
		t.Fatalf("state or detail missing:\n%s", document)
	}
}
