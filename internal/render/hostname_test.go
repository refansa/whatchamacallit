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
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/render/html"
)

const hostnameFixture = "unit-host"

func TestHostnameReachesEveryRenderer(t *testing.T) {
	system := collect.NewSystem()
	system.Hostname = func() (string, error) {
		return hostnameFixture, nil
	}
	data := &model.Data{}
	if err := system.Fill(t.Context(), data); err != nil {
		t.Fatalf("Fill returned %v", err)
	}

	var tree bytes.Buffer
	render.NewTree(data).Fprint(&tree)
	var table bytes.Buffer
	render.NewTable(data).Fprint(&table)
	var mirror bytes.Buffer
	if err := render.NewJSON(data).Fprint(&mirror); err != nil {
		t.Fatalf("JSON render: %v", err)
	}
	var page bytes.Buffer
	if err := html.New(data).Fprint(&page); err != nil {
		t.Fatalf("HTML render: %v", err)
	}

	for name, out := range map[string]string{
		"tree":  tree.String(),
		"table": table.String(),
		"json":  mirror.String(),
		"html":  page.String(),
	} {
		if !strings.Contains(out, hostnameFixture) {
			t.Errorf("%s renderer lost the hostname", name)
		}
	}
}
