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

// Reference documentation:
// https://pcisig.com/specifications
// https://wiki.osdev.org/PCI

const (
	ISABridgeClass         = 0x060100
	DisplayControllerClass = 0x030000
)

type Device struct {
	Address    string
	BusAddress string
	Name       string
	VendorID   uint16
	DeviceID   uint16
	Class      uint32
}

func FindChipset(devices []Device) (Device, bool) {
	for _, device := range devices {
		if device.Class == ISABridgeClass {
			return device, true
		}
	}
	return Device{}, false
}

var vendorNames = map[uint16]string{
	0x1002: "AMD",
	0x1022: "AMD",
	0x10de: "NVIDIA",
	0x1af4: "Red Hat",
	0x1d17: "Zhaoxin",
	0x8086: "Intel",
}

func VendorName(vendor uint16) (string, bool) {
	name, ok := vendorNames[vendor]
	return name, ok
}
