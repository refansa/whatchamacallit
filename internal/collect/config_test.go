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

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

func TestAllCollectors(t *testing.T) {
	names := make([]string, 0, 9)
	cfg := config.Default()
	for _, collector := range collect.All(&cfg) {
		names = append(names, collector.Name())
	}
	want := []string{
		"system",
		"user",
		"about",
		"cpu",
		"motherboard",
		"memory",
		"graphics",
		"caches",
		"bench",
	}
	if len(names) != len(want) {
		t.Fatalf("collectors = %v", names)
	}
	for index, name := range want {
		if names[index] != name {
			t.Errorf("collector %d = %q, want %q", index, names[index], name)
		}
	}
}

func TestMotherboardDisabledDMI(t *testing.T) {
	cfg := config.Default()
	cfg.Disabled["dmi"] = true
	collector := collect.NewMotherboardWithConfig(&cfg)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Motherboard").Frames
	if len(frames) != 2 {
		t.Fatalf("frames = %d", len(frames))
	}
	for _, frame := range frames {
		for _, label := range frame.Labels {
			if label.Value.State != model.StateUnavailable {
				t.Errorf("%s/%s state = %v", frame.Name, label.Name, label.Value.State)
			}
		}
	}
}

func TestMemoryDisabledDMI(t *testing.T) {
	cfg := config.Default()
	cfg.Disabled["dmi"] = true
	collector := collect.NewMemoryWithConfig(&cfg)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Memory").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d", len(frames))
	}
	for _, label := range frames[0].Labels {
		if label.Value.State != model.StateUnavailable {
			t.Errorf("%s state = %v", label.Name, label.Value.State)
		}
	}
}

func TestCPUDisabledSources(t *testing.T) {
	cfg := config.Default()
	cfg.Disabled["dmi"] = true
	cfg.Disabled["hwmon"] = true
	collector := collect.NewCPUWithConfig(&cfg)
	collector.Vendor = func() cpuid.Vendor {
		return cpuid.VendorIntel
	}
	collector.ARM = func() cpuid.ArmIdentity {
		return cpuid.ArmIdentity{}
	}
	collector.Leaf1 = func() (uint32, bool) {
		return 0x000006A9, true
	}
	collector.Brand = func() (string, string) {
		return "Intel(R) Core(TM) i7", ""
	}

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	temperature, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
	if !ok || temperature.State != model.StateUnavailable {
		t.Errorf("temperature = %+v", temperature)
	}
	vendor, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Vendor")
	if !ok || vendor.Text != "Intel" {
		t.Errorf("vendor = %+v", vendor)
	}
}

func TestCPUConfigTemperatureUnit(t *testing.T) {
	cfg := config.Default()
	cfg.TemperatureUnit = format.Fahrenheit
	collector := collect.NewCPUWithConfig(&cfg)
	collector.Vendor = func() cpuid.Vendor {
		return cpuid.VendorIntel
	}
	collector.ARM = func() cpuid.ArmIdentity {
		return cpuid.ArmIdentity{}
	}
	collector.Leaf1 = func() (uint32, bool) {
		return 0x000006A9, true
	}
	collector.Brand = func() (string, string) {
		return "Intel(R) Core(TM) i7", ""
	}
	collector.Temperature = func(core int) (float64, error) {
		return 45, nil
	}

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	temperature, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
	if !ok || temperature.Text != "113.00°F" {
		t.Errorf("temperature = %+v", temperature)
	}
}
