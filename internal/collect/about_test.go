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

package collect_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/version"
)

func TestAboutFillsBuildMetadata(t *testing.T) {
	d := &model.Data{}
	if err := collect.NewAbout().Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}

	frame := d.Tab("About").Frame("About")
	want := map[string]string{
		"Version": version.Version(),
		"Author":  version.Author(),
		"Site":    version.Site(),
	}
	if len(frame.Labels) != len(want) {
		t.Fatalf("labels = %d, want %d", len(frame.Labels), len(want))
	}
	for _, label := range frame.Labels {
		if label.Value.Text != want[label.Name] {
			t.Errorf("%s = %q, want %q", label.Name, label.Value.Text, want[label.Name])
		}
	}

	licenseFrame := d.Tab("About").Frame("License")
	values := map[string]string{}
	for _, label := range licenseFrame.Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Copyright"] != version.Copyright() {
		t.Errorf("copyright = %q", values["Copyright"])
	}
	if !strings.Contains(values["License"], version.License()) {
		t.Errorf("license = %q", values["License"])
	}
	if values["Warranty"] != version.Warranty() {
		t.Errorf("warranty = %q", values["Warranty"])
	}

	content, err := os.ReadFile(filepath.Join("..", "..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "MIT License") {
		t.Errorf("LICENSE no longer names MIT")
	}
}
