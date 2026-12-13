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

func TestSocketFor(t *testing.T) {
	tests := []struct {
		name     string
		vendor   cpuid.Vendor
		codename string
		brand    string
		want     string
		found    bool
	}{
		{
			"codename only",
			cpuid.VendorAMD,
			"Ryzen 7 (Pinnacle Ridge)",
			"",
			"AM4 (PGA-1331)",
			true,
		},
		{
			"brand model only",
			cpuid.VendorIntel,
			"",
			"Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz",
			"BGA 1356",
			true,
		},
		{
			"codename only Ivy Bridge",
			cpuid.VendorIntel,
			"Ivy Bridge-EP/EX",
			"",
			"LGA 2011",
			true,
		},
		{
			"codename and model",
			cpuid.VendorIntel,
			"Core i7 (Kaby Lake-R)",
			"Intel(R) Core(TM) i7-8650U",
			"BGA 1356",
			true,
		},
		{
			"unknown",
			cpuid.VendorIntel,
			"Unknown CPU",
			"Some CPU",
			"",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			socket, found := cpuid.SocketFor(tt.vendor, tt.codename, tt.brand)
			if found != tt.found || socket != tt.want {
				t.Errorf("SocketFor() = %q, %v, want %q, %v", socket, found, tt.want, tt.found)
			}
		})
	}
}

func TestSocketTableValidity(t *testing.T) {
	for index, entry := range cpuid.Sockets() {
		if entry.Socket == "" {
			t.Errorf("entry %d has an empty socket", index)
		}
		if entry.Codename == "" && entry.Model == "" {
			t.Errorf("entry %d has neither codename nor model", index)
		}
	}
}
