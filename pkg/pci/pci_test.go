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

func TestFindChipsetPicksTheISABridge(t *testing.T) {
	devices := []Device{
		{
			Address:  "0000:00:01.0",
			VendorID: 0x10de,
			DeviceID: 0x2484,
			Class:    0x030000,
		},
		{
			Address:  "0000:00:14.0",
			VendorID: 0x1022,
			DeviceID: 0x790e,
			Class:    ISABridgeClass,
		},
		{
			Address:  "0000:00:1f.0",
			VendorID: 0x8086,
			DeviceID: 0x7a04,
			Class:    ISABridgeClass,
		},
	}
	chipset, ok := FindChipset(devices)
	if !ok {
		t.Fatal("expected a chipset")
	}
	if chipset.VendorID != 0x1022 || chipset.DeviceID != 0x790e {
		t.Errorf("chipset = %+v", chipset)
	}
	if _, ok := FindChipset(nil); ok {
		t.Error("empty list should not report a chipset")
	}
}
