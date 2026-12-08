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
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

func TestSystemMemoryUsesOneUnit(t *testing.T) {
	d := &model.Data{}
	if err := systemWith(func() (string, error) { return "host", nil }).Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}

	memory := d.Tab("System").Frame("Memory")
	used := memory.Labels[0].Value.Text
	if used != " 8.00 GiB / 16.00 GiB" {
		t.Errorf("used = %q", used)
	}
	for _, label := range memory.Labels {
		if !strings.Contains(label.Value.Text, "GiB") || strings.Contains(label.Value.Text, "MiB") {
			t.Errorf("%s does not use the total's unit: %q", label.Name, label.Value.Text)
		}
	}
}

func TestSystemSwapRow(t *testing.T) {
	c := systemWith(func() (string, error) { return "host", nil })
	c.Memory = func() (sysinfo.Memory, error) {
		return sysinfo.Memory{
			Total:     16 * gib,
			Used:      8 * gib,
			Free:      4 * gib,
			SwapTotal: 2 * gib,
			SwapUsed:  1 * gib,
			SwapKnown: true,
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	memory := d.Tab("System").Frame("Memory")
	var swap string
	for _, label := range memory.Labels {
		if label.Name == "Swap" {
			swap = label.Value.Text
		}
	}
	if swap != "1.00 GiB / 2.00 GiB" {
		t.Errorf("swap = %q", swap)
	}
}

func TestSystemHidesZeroSwap(t *testing.T) {
	c := systemWith(func() (string, error) { return "host", nil })
	c.Memory = func() (sysinfo.Memory, error) {
		return sysinfo.Memory{
			Total:        16 * gib,
			Used:         8 * gib,
			Free:         8 * gib,
			BuffersKnown: true,
			CachedKnown:  true,
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	for _, label := range d.Tab("System").Frame("Memory").Labels {
		if label.Name == "Swap" {
			t.Errorf("zero swap rendered: %+v", label)
		}
	}
}
