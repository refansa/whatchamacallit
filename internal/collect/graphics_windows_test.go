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
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/gpu"
)

func TestGraphicsDriverUnavailableOnWindows(t *testing.T) {
	collector := graphicsCollector(t, graphicsAdapters(), nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(d.Tab("Graphics").Frames[0])["Driver"]
	if value.State != model.StateUnavailable {
		t.Errorf("state = %v, want unavailable", value.State)
	}
}

func TestGraphicsLiveRowsUnavailableOnWindows(t *testing.T) {
	collector := graphicsCollector(t, []gpu.Adapter{
		{
			Index:    0,
			VendorID: 0x8086,
			DeviceID: 0x5917,
			BusID:    "0000:00:02.0",
		},
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := labelMap(d.Tab("Graphics").Frames[0])
	for _, name := range []string{
		"UMD Version",
		"Temperature",
		"Usage",
		"Core Voltage",
		"Power Avg",
		"Core Clock",
		"Memory Clock",
		"Resizable BAR",
	} {
		if values[name].State != model.StateUnavailable {
			t.Errorf("%s state = %v, want unavailable", name, values[name].State)
		}
	}
}
