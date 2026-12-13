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

package gpu

import (
	"testing"

	"github.com/refansa/whatchamacallit/pkg/pci"
)

func TestDisplayAdaptersSeparateBusAndInstance(t *testing.T) {
	devices := []pci.Device{
		{
			Address:    "4&16866de7&0&0010",
			BusAddress: "0000:03:00.0",
			Name:       "AMD Radeon HD 7670",
			VendorID:   0x1002,
			DeviceID:   0x675b,
			Class:      pci.DisplayControllerClass,
		},
	}
	adapters := displayAdapters(devices)
	if len(adapters) != 1 {
		t.Fatalf("adapters = %d, want 1", len(adapters))
	}
	if adapters[0].BusID != "0000:03:00.0" {
		t.Errorf("BusID = %q", adapters[0].BusID)
	}
	if adapters[0].Paths.InstanceID != "4&16866de7&0&0010" {
		t.Errorf("InstanceID = %q", adapters[0].Paths.InstanceID)
	}
	if adapters[0].Name != "AMD Radeon HD 7670" {
		t.Errorf("Name = %q", adapters[0].Name)
	}
	if adapters[0].Vendor != "AMD" {
		t.Errorf("Vendor = %q", adapters[0].Vendor)
	}
}
