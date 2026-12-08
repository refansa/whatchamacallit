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

package cpuid

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVendorMapping(t *testing.T) {
	tests := []struct {
		identifier string
		vendor     Vendor
		name       string
	}{
		{
			"GenuineIntel",
			VendorIntel,
			"Intel",
		},
		{
			"AuthenticAMD",
			VendorAMD,
			"AMD",
		},
		{
			"CentaurHauls",
			VendorCentaur,
			"Centaur",
		},
		{
			"HygonGenuine",
			VendorHygon,
			"Hygon",
		},
		{
			"UMC UMC UMC ",
			VendorUMC,
			"UMC",
		},
		{
			"NotAVendor",
			VendorUnknown,
			"unknown",
		},
	}
	for _, test := range tests {
		vendor := VendorFromString(test.identifier)
		if vendor != test.vendor {
			t.Errorf("VendorFromString(%q) = %d, want %d", test.identifier, vendor, test.vendor)
		}
		if vendor.String() != test.name {
			t.Errorf("%q name = %q, want %q", test.identifier, vendor.String(), test.name)
		}
	}
}

func TestVendorFromLeafFixtures(t *testing.T) {
	tests := []struct {
		file string
		want Vendor
	}{
		{
			"leaf0_genuineintel.bin",
			VendorIntel,
		},
		{
			"leaf0_authenticamd.bin",
			VendorAMD,
		},
		{
			"leaf0_centaurhauls.bin",
			VendorCentaur,
		},
	}
	for _, test := range tests {
		data, err := os.ReadFile(filepath.Join("testdata", "cpuid", test.file))
		if err != nil {
			t.Fatalf("read %s: %v", test.file, err)
		}
		_, ebx, ecx, edx := binary.LittleEndian.Uint32(data[0:4]), binary.LittleEndian.Uint32(data[4:8]),
			binary.LittleEndian.Uint32(data[8:12]), binary.LittleEndian.Uint32(data[12:16])
		if got := VendorFromString(vendorFromRegisters(ebx, ecx, edx)); got != test.want {
			t.Errorf("%s = %d, want %d", test.file, got, test.want)
		}
	}
}

func TestDetectVendorMatchesProc(t *testing.T) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "386" {
		t.Skip("no CPUID outside x86")
	}
	expected := fallbackVendorIdentifier()
	if expected == "" {
		t.Skip("no vendor_id in /proc/cpuinfo")
	}
	if got := DetectVendor(); got != VendorFromString(expected) {
		t.Errorf("DetectVendor = %d, /proc/cpuinfo %q gives %d", got, expected, VendorFromString(expected))
	}
}
