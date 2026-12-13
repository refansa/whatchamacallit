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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/dmi"
)

func memoryTable(t *testing.T, name string) *dmi.Table {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "dmi", "testdata", "dmi", name))
	if err != nil {
		t.Fatal(err)
	}
	table, err := dmi.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func TestMemoryBuildsOccupiedFrames(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) { return memoryTable(t, "memory.bin"), nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(frames))
	}
	if frames[0].Name != "Stick 0" || frames[1].Name != "Stick 1" {
		t.Errorf("frame names = %q, %q", frames[0].Name, frames[1].Name)
	}
	second := map[string]string{}
	for _, label := range frames[1].Labels {
		second[label.Name] = label.Value.Text
	}
	if second["Voltage"] != "1.200 V (min) / 1.350 V (max)" {
		t.Errorf("second voltage = %q", second["Voltage"])
	}
	first := map[string]string{}
	for _, label := range frames[0].Labels {
		first[label.Name] = label.Value.Text
	}
	if first["Manufacturer"] != "Micron" || second["Manufacturer"] != "Samsung" {
		t.Errorf("manufacturers = %q, %q", first["Manufacturer"], second["Manufacturer"])
	}
	values := map[string]string{}
	for _, label := range frames[0].Labels {
		values[label.Name] = label.Value.Text
	}
	want := map[string]string{
		"Manufacturer":   "Micron",
		"Part Number":    "MT53E512M32D2DS-053",
		"Type":           "DDR4",
		"Type Detail":    "Synchronous Unbuffered",
		"Device Locator": "DIMM 0",
		"Bank Locator":   "BANK 0",
		"Size":           "8192 MBytes",
		"Rank":           "2",
		"Speed":          "3200 MT/s (configured) / 3200 MT/s (max)",
		"Voltage":        "1.200 V (min) / 1.200 V (configured) / 1.200 V (max)",
	}
	for name, expected := range want {
		if values[name] != expected {
			t.Errorf("%s = %q, want %q", name, values[name], expected)
		}
	}
}

func TestMemoryFallsBackWhenTableFails(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) {
		return nil, errors.New("bad table")
	}
	c.Fallback = func() ([]dmi.MemoryDevice, bool) {
		return []dmi.MemoryDevice{
			{
				Locator:         "DIMM 0",
				Manufacturer:    "WMI Vendor",
				SizeMB:          16384,
				SizeKnown:       true,
				ConfiguredSpeed: 3200,
				MaximumSpeed:    3200,
			},
		}, true
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if frames[0].Labels[0].Value.Text != "WMI Vendor" {
		t.Errorf("manufacturer = %q", frames[0].Labels[0].Value.Text)
	}
}

func TestMemorySkipsEmptyStrings(t *testing.T) {
	const memoryDeviceType = 17
	table := memoryTable(t, "memory.bin")
	blanked := false
	for index := range table.Structures {
		if table.Structures[index].Type != memoryDeviceType {
			continue
		}
		table.Structures[index].Strings = []string{
			"",
			"",
			"",
		}
		blanked = true
		break
	}
	if !blanked {
		t.Fatal("no memory device structure in the fixture")
	}

	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) { return table, nil }
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]string{}
	for _, label := range d.Tab("Memory").Frames[0].Labels {
		values[label.Name] = label.Value.Text
	}
	for _, name := range []string{
		"Manufacturer",
		"Part Number",
		"Device Locator",
		"Bank Locator",
	} {
		if _, ok := values[name]; ok {
			t.Errorf("%s should be omitted, got %q", name, values[name])
		}
	}
	if values["Size"] == "" {
		t.Error("Size should still render")
	}
}

func TestMemoryHelperUnavailableRendersUnavailable(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) {
		return nil, fmt.Errorf("%w: %w", dmi.ErrHelperUnavailable, errors.New("dial: no such file"))
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if len(frames[0].Labels) == 0 {
		t.Fatal("no labels rendered")
	}
	for _, label := range frames[0].Labels {
		if label.Value.State != model.StateUnavailable {
			t.Errorf("%s state = %v", label.Name, label.Value.State)
		}
	}
}

func TestMemoryOtherErrorsAbort(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) {
		return nil, errors.New("corrupt table")
	}
	c.Fallback = func() ([]dmi.MemoryDevice, bool) {
		return nil, false
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err == nil {
		t.Fatal("expected an error")
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	for _, label := range frames[0].Labels {
		if label.Value.State != model.StateUnavailable {
			t.Errorf("%s state = %v", label.Name, label.Value.State)
		}
	}
}

func TestMemoryUsesExtendedSize(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) { return memoryTable(t, "extended.bin"), nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if got := frames[0].Labels[6].Value.Text; got != "32768 MBytes" {
		t.Errorf("size = %q", got)
	}
}

func TestMemoryUnknownSizeSkipsFrame(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) { return memoryTable(t, "unknown.bin"), nil }

	d := &model.Data{}
	err := c.Fill(context.Background(), d)
	if err == nil || !strings.Contains(err.Error(), "DIMM 0") {
		t.Fatalf("err = %v", err)
	}
	if got := len(d.Tab("Memory").Frames); got != 0 {
		t.Errorf("frames = %d, want 0", got)
	}
}

func TestMemorySkipsEmptySlots(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) { return memoryTable(t, "empty.bin"), nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if got := len(d.Tab("Memory").Frames); got != 0 {
		t.Errorf("frames = %d, want 0", got)
	}
}

func TestMemoryFillIsIdempotent(t *testing.T) {
	c := collect.NewMemory()
	c.Table = func() (*dmi.Table, error) {
		return memoryTable(t, "memory.bin"), nil
	}

	d := &model.Data{}
	for range 2 {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
	}
	if got := len(d.Tab("Memory").Frames); got != 2 {
		t.Errorf("frames = %d, want 2", got)
	}
}
