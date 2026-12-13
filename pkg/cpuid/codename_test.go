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

package cpuid_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

func TestCodename(t *testing.T) {
	tests := []struct {
		name   string
		vendor cpuid.Vendor
		family uint32
		model  uint32
		brand  string
		want   string
		tech   string
		found  bool
	}{
		{
			"Intel hybrid",
			cpuid.VendorIntel,
			0x6,
			0x97,
			"Intel(R) Core(TM) i7-12700K",
			"Core i7 (Alder Lake-S)",
			"Intel 7",
			true,
		},
		{
			"Intel Kaby Lake-R",
			cpuid.VendorIntel,
			0x6,
			0x8E,
			"Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz",
			"Core i7 (Kaby Lake-R)",
			"14+ nm",
			true,
		},
		{
			"AMD Zen",
			cpuid.VendorAMD,
			0x17,
			0x08,
			"AMD Ryzen 7 2700X Eight-Core Processor",
			"Ryzen 7 (Pinnacle Ridge)",
			"GF 12LP",
			true,
		},
		{
			"AMD legacy",
			cpuid.VendorAMD,
			0x10,
			0x04,
			"AMD Phenom(tm) II X4 940 Processor",
			"Phenom II X4 (Deneb)",
			"45 nm",
			true,
		},
		{
			"Intel Ivy Bridge-EP",
			cpuid.VendorIntel,
			0x6,
			0x3E,
			"Intel(R) Xeon(R) CPU E5-2670 v2 @ 2.50GHz",
			"Ivy Bridge-EP/EX",
			"22 nm",
			true,
		},
		{
			"absent",
			cpuid.VendorIntel,
			0x6,
			0x12,
			"Intel(R) Pentium(R) III",
			"",
			"",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, found := cpuid.LookupCodename(tt.vendor, tt.family, tt.model, tt.brand)
			if found != tt.found {
				t.Fatalf("found = %v, want %v", found, tt.found)
			}
			if entry.Name != tt.want {
				t.Errorf("name = %q, want %q", entry.Name, tt.want)
			}
			if entry.Technology != tt.tech {
				t.Errorf("technology = %q, want %q", entry.Technology, tt.tech)
			}
		})
	}
}

func TestCodenameTableValidity(t *testing.T) {
	entries := cpuid.Codenames()
	for index, entry := range entries {
		if entry.Name == "" {
			t.Errorf("entry %d has an empty name", index)
		}
		if index == 0 {
			continue
		}
		previous := entries[index-1]
		if entry.Vendor < previous.Vendor ||
			(entry.Vendor == previous.Vendor && entry.Family < previous.Family) ||
			(entry.Vendor == previous.Vendor && entry.Family == previous.Family && entry.Model < previous.Model) {
			t.Errorf("entry %d is out of order", index)
		}
		if entry.Vendor == previous.Vendor && entry.Family == previous.Family && entry.Model == previous.Model && entry.Pattern == previous.Pattern {
			t.Errorf("entry %d duplicates the previous key", index)
		}
	}
}

func TestTechnology(t *testing.T) {
	tests := []struct {
		vendor cpuid.Vendor
		family uint32
		model  uint32
		brand  string
		want   string
	}{
		{
			cpuid.VendorIntel,
			0x6,
			0x8E,
			"Intel(R) Core(TM) i7-8650U",
			"14+ nm",
		},
		{
			cpuid.VendorAMD,
			0x17,
			0x71,
			"AMD Ryzen 5 3600",
			"TSMC N7FF",
		},
		{
			cpuid.VendorIntel,
			0x6,
			0x97,
			"Intel(R) Core(TM) i7-12700K",
			"Intel 7",
		},
		{
			cpuid.VendorIntel,
			0x6,
			0x12,
			"Intel(R) Pentium(R) III",
			"",
		},
	}
	for _, tt := range tests {
		entry, _ := cpuid.LookupCodename(tt.vendor, tt.family, tt.model, tt.brand)
		if entry.Technology != tt.want {
			t.Errorf("technology for %s = %q, want %q", tt.brand, entry.Technology, tt.want)
		}
	}
}
