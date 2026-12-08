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
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
	"github.com/refansa/whatchamacallit/pkg/dmi"
)

func cpuWith(leaf1 uint32) collect.CPU {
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
