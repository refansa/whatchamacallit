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
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cache"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
	"github.com/refansa/whatchamacallit/pkg/dmi"
	"github.com/refansa/whatchamacallit/pkg/hwmon"
	"github.com/refansa/whatchamacallit/pkg/topology"
)

func cpuWith(leaf1 uint32) *collect.CPU {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorIntel }
	c.ARM = func() cpuid.ArmIdentity { return cpuid.ArmIdentity{} }
	c.Leaf1 = func() (uint32, bool) { return leaf1, true }
	c.Brand = func() (string, string) { return "Intel(R) Core(TM) i7", " raw brand " }
	return c
}

func TestCPUFormatsIdentity(t *testing.T) {
	c := cpuWith(0x000006A9)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Processor")
	want := map[string]string{
		"Vendor":        "Intel",
		"Family":        "0x6",
		"Disp. Family":  "0x6",
		"Model":         "0xA",
		"Disp. Model":   "0xA",
		"Stepping":      "9",
		"Specification": "Intel(R) Core(TM) i7",
	}
	for _, label := range frame.Labels {
		if value, ok := want[label.Name]; ok && label.Value.Text != value {
			t.Errorf("%s = %q, want %q", label.Name, label.Value.Text, value)
		}
	}
	for _, label := range frame.Labels {
		if label.Name == "Family" && label.Value.Detail == "" {
			t.Error("raw identity detail is empty")
		}
	}
}

func TestCPUFormatsExtendedIdentity(t *testing.T) {
	c := cpuWith(0x00830F50)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Processor")
	values := map[string]string{}
	for _, label := range frame.Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Disp. Family"] != "0x17" {
		t.Errorf("display family = %q", values["Disp. Family"])
	}
	if values["Disp. Model"] != "0x35" {
		t.Errorf("display model = %q", values["Disp. Model"])
	}
}

func TestCPUARMIdentity(t *testing.T) {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorARM }
	c.ARM = func() cpuid.ArmIdentity {
		return cpuid.ArmIdentity{
			Implementer: 0x41,
			Variant:     0x1,
			Part:        0xD0B,
			Revision:    2,
			Present:     true,
		}
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Processor")
	values := map[string]string{}
	for _, label := range frame.Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Implementer"] != "0x41" || values["Part Number"] != "0xD0B" || values["Revision"] != "2" {
		t.Errorf("ARM values = %v", values)
	}
	if _, ok := values["Family"]; ok {
		t.Error("x86 rows rendered on ARM")
	}
}

func TestCPUUnknownVendor(t *testing.T) {
	c := cpuWith(0)
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorUnknown }
	c.Leaf1 = func() (uint32, bool) { return 0, false }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Processor")
	for _, label := range frame.Labels {
		if label.Name == "Family" && label.Value.State != model.StateUnknown {
			t.Errorf("family state = %v", label.Value.State)
		}
	}
	if frame.Labels[0].Value.Text != "unknown" {
		t.Errorf("vendor = %q", frame.Labels[0].Value.Text)
	}
}

func TestCPUCodenameAndPackage(t *testing.T) {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorIntel }
	c.ARM = func() cpuid.ArmIdentity { return cpuid.ArmIdentity{} }
	c.Leaf1 = func() (uint32, bool) { return 0x000806EA, true }
	c.Brand = func() (string, string) { return "Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz", "" }
	c.DMI = func() (*dmi.Table, error) {
		data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "dmi", "testdata", "dmi", "laptop.bin"))
		if err != nil {
			return nil, err
		}
		return dmi.Parse(data)
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]string{}
	for _, label := range d.Tab("CPU").Frame("Processor").Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Code Name"] != "Core i7 (Kaby Lake-R)" {
		t.Errorf("Code Name = %q", values["Code Name"])
	}
	if values["Package"] != "BGA 1356" {
		t.Errorf("Package = %q", values["Package"])
	}
	if values["Technology"] != "14+ nm" {
		t.Errorf("Technology = %q", values["Technology"])
	}
}

func TestCPUPackageFallback(t *testing.T) {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorIntel }
	c.ARM = func() cpuid.ArmIdentity { return cpuid.ArmIdentity{} }
	c.Leaf1 = func() (uint32, bool) { return 0x000806EA, true }
	c.Brand = func() (string, string) { return "Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz", "" }
	c.DMI = func() (*dmi.Table, error) { return nil, errors.New("unavailable") }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]string{}
	for _, label := range d.Tab("CPU").Frame("Processor").Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Package"] != "BGA 1356" {
		t.Errorf("Package = %q", values["Package"])
	}
}

func TestCPUIvyBridgeEP(t *testing.T) {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorIntel }
	c.ARM = func() cpuid.ArmIdentity { return cpuid.ArmIdentity{} }
	c.Leaf1 = func() (uint32, bool) { return 0x000306EA, true }
	c.Brand = func() (string, string) { return "Intel(R) Xeon(R) CPU E5-2670 v2 @ 2.50GHz", "" }
	c.DMI = func() (*dmi.Table, error) { return nil, errors.New("unavailable") }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]model.Value{}
	for _, label := range d.Tab("CPU").Frame("Processor").Labels {
		values[label.Name] = label.Value
	}
	if values["Code Name"].Text != "Ivy Bridge-EP/EX" {
		t.Errorf("Code Name = %q", values["Code Name"].Text)
	}
	if values["Package"].Text != "LGA 2011" {
		t.Errorf("Package = %q", values["Package"].Text)
	}
	if values["Technology"].Text != "22 nm" {
		t.Errorf("Technology = %q", values["Technology"].Text)
	}
}

func TestCPUUnknownCodenameState(t *testing.T) {
	c := collect.NewCPU()
	c.Vendor = func() cpuid.Vendor { return cpuid.VendorIntel }
	c.ARM = func() cpuid.ArmIdentity { return cpuid.ArmIdentity{} }
	c.Leaf1 = func() (uint32, bool) { return 0x00010620, true }
	c.Brand = func() (string, string) { return "Intel(R) Pentium(R) III", "" }
	c.DMI = func() (*dmi.Table, error) { return nil, errors.New("unavailable") }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	for _, label := range d.Tab("CPU").Frame("Processor").Labels {
		if label.Name != "Code Name" {
			continue
		}
		if label.Value.State != model.StateUnknown {
			t.Errorf("state = %v", label.Value.State)
		}
		if label.Value.Detail == "" {
			t.Error("unknown codename has no detail")
		}
	}
}

func TestCPUFormatsCores(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{
			Cores:   4,
			Threads: 8,
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Count")
	value, ok := labelValue(frame, "Cores")
	if !ok {
		t.Fatal("Cores label missing")
	}
	if value.Text != "4" {
		t.Errorf("Cores = %q", value.Text)
	}
	threads, ok := labelValue(frame, "Threads")
	if !ok {
		t.Fatal("Threads label missing")
	}
	if threads.Text != "8" {
		t.Errorf("Threads = %q", threads.Text)
	}
}

func TestCPUCoresFallBackToLogicalCount(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{}, errors.New("no sysfs")
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Count")
	value, ok := labelValue(frame, "Cores")
	if !ok {
		t.Fatal("Cores label missing")
	}
	if value.Text != strconv.Itoa(runtime.NumCPU()) {
		t.Errorf("Cores = %q", value.Text)
	}
	if value.Detail != "no sysfs" {
		t.Errorf("detail = %q", value.Detail)
	}
	threads, ok := labelValue(frame, "Threads")
	if !ok {
		t.Fatal("Threads label missing")
	}
	if threads.Text != strconv.Itoa(runtime.NumCPU()) {
		t.Errorf("Threads = %q", threads.Text)
	}
}

func labelValue(frame *model.Frame, name string) (model.Value, bool) {
	for _, label := range frame.Labels {
		if label.Name == name {
			return label.Value, true
		}
	}
	return model.Value{}, false
}

func TestCPUFormatsUsage(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Usage = func() (float64, error) {
		return 12.5, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Clocks")
	value, ok := labelValue(frame, "Usage")
	if !ok {
		t.Fatal("Usage label missing")
	}
	if value.Text != " 12.50 %" {
		t.Errorf("Usage = %q", value.Text)
	}
}

func TestCPUUsageError(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Usage = func() (float64, error) {
		return 0, errors.New("no stat")
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Clocks"), "Usage")
	if !ok {
		t.Fatal("Usage label missing")
	}
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "no stat" {
		t.Errorf("detail = %q", value.Detail)
	}
}

func TestCPUUsageNeedsTwoSamples(t *testing.T) {
	c := cpuWith(0x000006A9)
	calls := 0
	c.Usage = func() (float64, error) {
		calls++
		if calls == 1 {
			return 0, nil
		}
		return 25, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Clocks"), "Usage")
	if !ok {
		t.Fatal("Usage label missing")
	}
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "needs two samples" {
		t.Errorf("detail = %q", value.Detail)
	}

	d = &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok = labelValue(d.Tab("CPU").Frame("Clocks"), "Usage")
	if !ok {
		t.Fatal("Usage label missing")
	}
	if value.State != model.StateKnown || value.Text != " 25.00 %" {
		t.Errorf("value = %+v", value)
	}
}

func TestCPUUsageWarmup(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Warmup = true
	c.WarmupDelay = time.Millisecond
	calls := 0
	c.Usage = func() (float64, error) {
		calls++
		if calls == 1 {
			return 0, nil
		}
		return 40, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Clocks"), "Usage")
	if !ok {
		t.Fatal("Usage label missing")
	}
	if value.State != model.StateKnown || value.Text != " 40.00 %" {
		t.Errorf("value = %+v", value)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
}

func TestCPUTemperatureUnits(t *testing.T) {
	cases := []struct {
		name string
		unit format.TemperatureUnit
		want string
	}{
		{
			name: "celsius",
			unit: format.Celsius,
			want: "45.00°C",
		},
		{
			name: "fahrenheit",
			unit: format.Fahrenheit,
			want: "113.00°F",
		},
		{
			name: "kelvin",
			unit: format.Kelvin,
			want: "318.15K",
		},
		{
			name: "rankine",
			unit: format.Rankine,
			want: "572.67Ra",
		},
	}
	for _, testCase := range cases {
		c := cpuWith(0x000006A9)
		c.Temperature = func(core int) (float64, error) {
			return 45, nil
		}
		c.Unit = testCase.unit

		d := &model.Data{}
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("%s: Fill returned %v", testCase.name, err)
		}
		value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
		if !ok {
			t.Fatalf("%s: Temp. label missing", testCase.name)
		}
		if value.Text != testCase.want {
			t.Errorf("%s: Temp. = %q, want %q", testCase.name, value.Text, testCase.want)
		}
	}
}

func TestCPUTemperatureUsesSelectedCore(t *testing.T) {
	selected := -1
	c := cpuWith(0x000006A9)
	c.Temperature = func(core int) (float64, error) {
		selected = core
		return 45, nil
	}

	d := &model.Data{}
	d.Selection.Core = 3
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if selected != 3 {
		t.Errorf("core = %d", selected)
	}
}

func TestCPUTemperatureError(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Temperature = func(core int) (float64, error) {
		return 0, errors.New("no sensor")
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
	if !ok {
		t.Fatal("Temp. label missing")
	}
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "no sensor" {
		t.Errorf("detail = %q", value.Detail)
	}
}

func TestCPUTemperatureNoThermalZone(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Temperature = func(core int) (float64, error) {
		return 0, hwmon.ErrNoThermalZone
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
	if !ok {
		t.Fatal("Temp. label missing")
	}
	if value.State != model.StateUnavailable {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "no ACPI thermal zone on this platform" {
		t.Errorf("detail = %q", value.Detail)
	}
}

func TestCPUFormatsClocks(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Current = func(core int) (float64, string, error) {
		return 1900, "", nil
	}
	c.Bus = func() (float64, error) {
		return 100, nil
	}
	c.MinMax = func(core int) (float64, float64, error) {
		return 800, 4200, nil
	}
	c.Usage = func() (float64, error) {
		return 12.5, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Clocks")
	if len(frame.Labels) != 4 {
		t.Fatalf("labels = %d", len(frame.Labels))
	}
	want := []struct {
		name  string
		value string
	}{
		{
			name:  "Core Speed",
			value: "1900 MHz",
		},
		{
			name:  "Multiplier",
			value: "x19.0 (8.0-42)",
		},
		{
			name:  "Bus Speed",
			value: "100.00 MHz",
		},
		{
			name:  "Usage",
			value: " 12.50 %",
		},
	}
	for index, expected := range want {
		label := frame.Labels[index]
		if label.Name != expected.name || label.Value.Text != expected.value {
			t.Errorf("label %d = %q/%q, want %q/%q", index, label.Name, label.Value.Text, expected.name, expected.value)
		}
	}
}

func TestCPUClocksZeroBus(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Current = func(core int) (float64, string, error) {
		return 1900, "", nil
	}
	c.Bus = func() (float64, error) {
		return 0, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Clocks")
	multiplier, ok := labelValue(frame, "Multiplier")
	if !ok || multiplier.State != model.StateUnknown {
		t.Errorf("multiplier = %+v", multiplier)
	}
	bus, ok := labelValue(frame, "Bus Speed")
	if !ok || bus.State != model.StateUnknown {
		t.Errorf("bus = %+v", bus)
	}
}

func TestCPUClocksMissingCore(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Current = func(core int) (float64, string, error) {
		return 0, "", errors.New("no frequency")
	}
	c.Bus = func() (float64, error) {
		return 100, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Clocks")
	core, ok := labelValue(frame, "Core Speed")
	if !ok || core.State != model.StateUnknown {
		t.Errorf("core speed = %+v", core)
	}
	multiplier, ok := labelValue(frame, "Multiplier")
	if !ok || multiplier.State != model.StateUnknown {
		t.Errorf("multiplier = %+v", multiplier)
	}
	bus, ok := labelValue(frame, "Bus Speed")
	if !ok || bus.Text != "100.00 MHz" {
		t.Errorf("bus = %+v", bus)
	}
}

func TestCPUTemperatureDisabled(t *testing.T) {
	c := cpuWith(0x000006A9)
	c.Temperature = func(core int) (float64, error) {
		return 0, model.ErrDisabled
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Temp.")
	if !ok || value.State != model.StateUnavailable {
		t.Errorf("temperature = %+v", value)
	}
}

func TestCPUConfigBusOverride(t *testing.T) {
	cfg := config.Default()
	cfg.BusClock = 100
	c := collect.NewCPUWithConfig(&cfg)
	c.Vendor = func() cpuid.Vendor {
		return cpuid.VendorIntel
	}
	c.ARM = func() cpuid.ArmIdentity {
		return cpuid.ArmIdentity{}
	}
	c.Leaf1 = func() (uint32, bool) {
		return 0x000006A9, true
	}
	c.Brand = func() (string, string) {
		return "Intel(R) Core(TM) i7", ""
	}
	c.Current = func(core int) (float64, string, error) {
		return 1900, "", nil
	}
	c.MinMax = func(core int) (float64, float64, error) {
		return 800, 4200, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frame := d.Tab("CPU").Frame("Clocks")
	bus, ok := labelValue(frame, "Bus Speed")
	if !ok || bus.Text != "100.00 MHz" {
		t.Errorf("bus = %+v", bus)
	}
	multiplier, ok := labelValue(frame, "Multiplier")
	if !ok || multiplier.Text != "x19.0 (8.0-42)" {
		t.Errorf("multiplier = %+v", multiplier)
	}
}

func TestCPUClocksUseSelectedCore(t *testing.T) {
	selected := -1
	c := cpuWith(0x000006A9)
	c.Current = func(core int) (float64, string, error) {
		selected = core
		return 1900, "", nil
	}
	c.Bus = func() (float64, error) {
		return 100, nil
	}

	d := &model.Data{}
	d.Selection.Core = 3
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if selected != 3 {
		t.Errorf("core = %d", selected)
	}
}

func TestCPUFormatsCaches(t *testing.T) {
	c := collect.NewCPU()
	c.Caches = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:     1,
				Kind:      cache.Data,
				SizeKB:    32,
				Instances: 4,
				Assoc:     8,
			},
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "L1 Data")
	if !ok {
		t.Fatal("L1 Data label missing")
	}
	if value.Text != "4 x 32 KB, 8-way" {
		t.Errorf("L1 Data = %q", value.Text)
	}
}

func TestCPUFormatsVoltage(t *testing.T) {
	c := collect.NewCPU()
	c.Voltage = func() (float64, error) {
		return 1.34, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Voltage")
	if !ok {
		t.Fatal("Voltage label missing")
	}
	if value.Text != "1.340 V" {
		t.Errorf("Voltage = %q", value.Text)
	}
}

func TestCPUFormatsInstructions(t *testing.T) {
	c := collect.NewCPU()
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{}, nil
	}
	c.Instructions = func(threads, cores int) string {
		return "HT, SSE"
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Processor"), "Instructions")
	if !ok {
		t.Fatal("Instructions label missing")
	}
	if value.Text != "HT, SSE" {
		t.Errorf("Instructions = %q", value.Text)
	}
}

func TestCPUFormatsTypes(t *testing.T) {
	c := collect.NewCPU()
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{
			Cores:   4,
			Threads: 8,
			Types: []topology.CoreType{
				{
					Purpose:  topology.PurposePerformance,
					Cores:    2,
					Threads:  4,
					FirstCPU: 0,
				},
				{
					Purpose:  topology.PurposeEfficiency,
					Cores:    2,
					Threads:  4,
					FirstCPU: 4,
				},
			},
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	var frames []model.Frame
	for _, frame := range d.Tab("CPU").Frames {
		if frame.Kind == model.KindCPUType {
			frames = append(frames, frame)
		}
	}
	if len(frames) != 2 {
		t.Fatalf("type frames = %d", len(frames))
	}
	if frames[0].Name != format.CPUTypeName(0, topology.PurposePerformance) {
		t.Errorf("frame 0 = %q", frames[0].Name)
	}
	if frames[1].Name != format.CPUTypeName(1, topology.PurposeEfficiency) {
		t.Errorf("frame 1 = %q", frames[1].Name)
	}
	value, ok := labelValue(&frames[0], "Cores")
	if !ok || value.Text != "2" {
		t.Errorf("frame 0 cores = %+v", value)
	}
}

func TestCPUFormatsTypesAreIdempotent(t *testing.T) {
	c := collect.NewCPU()
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{
			Cores:   4,
			Threads: 8,
			Types: []topology.CoreType{
				{
					Purpose:  topology.PurposePerformance,
					Cores:    2,
					Threads:  4,
					FirstCPU: 0,
				},
				{
					Purpose:  topology.PurposeEfficiency,
					Cores:    2,
					Threads:  4,
					FirstCPU: 4,
				},
			},
		}, nil
	}
	d := &model.Data{}
	for range 3 {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
	}
	typeFrames := 0
	for _, frame := range d.Tab("CPU").Frames {
		if frame.Kind == model.KindCPUType {
			typeFrames++
		}
	}
	if typeFrames != 2 {
		t.Errorf("type frames = %d, want 2", typeFrames)
	}
}

func TestCPUTypesUseSelectedType(t *testing.T) {
	selected := -1
	c := collect.NewCPU()
	c.Topology = func() (topology.Topology, error) {
		return topology.Topology{
			Cores:   4,
			Threads: 8,
			Types: []topology.CoreType{
				{
					Purpose:  topology.PurposePerformance,
					Cores:    2,
					Threads:  4,
					FirstCPU: 0,
				},
				{
					Purpose:  topology.PurposeEfficiency,
					Cores:    2,
					Threads:  4,
					FirstCPU: 4,
				},
			},
		}, nil
	}
	c.Current = func(core int) (float64, string, error) {
		selected = core
		return 800, "", nil
	}
	c.Bus = func() (float64, error) {
		return 100, nil
	}
	d := &model.Data{}
	d.Selection.Type = 1
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if selected != 4 {
		t.Errorf("core = %d", selected)
	}
	value, ok := labelValue(d.Tab("CPU").Frame("Count"), "Cores")
	if !ok || value.Text != "2" {
		t.Errorf("cores = %+v", value)
	}
}
