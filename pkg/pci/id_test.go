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

package pci

import (
	"testing"
)

func TestParseInstanceID(t *testing.T) {
	ids := []string{
		`PCI\VEN_1022&DEV_790E&SUBSYS_12341022&REV_51`,
		`PCI\VEN_1022&DEV_790E&CC_060100`,
	}
	vendor, device, ok := instanceID(ids)
	if !ok || vendor != 0x1022 || device != 0x790e {
		t.Errorf("ids = %x/%x/%v", vendor, device, ok)
	}
	if _, _, ok := parseInstanceID(`USB\VID_1234&PID_5678`); ok {
		t.Error("non-PCI identifier should not parse")
	}
}

func TestParseClassID(t *testing.T) {
	cases := map[string]uint32{
		`PCI\CC_060100`: ISABridgeClass,
		`PCI\CC_0601`:   ISABridgeClass,
		`PCI\CC_030000`: 0x030000,
	}
	for id, want := range cases {
		class, ok := parseClassID(id)
		if !ok || class != want {
			t.Errorf("%s = %#x/%v, want %#x", id, class, ok, want)
		}
	}
	if _, ok := parseClassID(`PCI\CC_06`); ok {
		t.Error("a two-digit class id should not parse")
	}
	if code := classCode([]string{
		`PCI\CC_030000`,
		`PCI\CC_060100`,
	}); code != 0x030000 {
		t.Errorf("classCode = %#x", code)
	}
}
