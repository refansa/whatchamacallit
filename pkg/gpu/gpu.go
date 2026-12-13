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

// Reference documentation:
// https://docs.kernel.org/gpu/drm-uapi.html
// https://www.kernel.org/doc/html/latest/gpu/drm-internals.html

import (
	"fmt"
	"sort"

	"github.com/refansa/whatchamacallit/pkg/pci"
)

type AdapterPaths struct {
	DRM        string
	Device     string
	Hwmon      string
	InstanceID string
}

type Adapter struct {
	Index        int
	Name         string
	Vendor       string
	VendorID     uint16
	DeviceID     uint16
	Driver       string
	DriverKind   Kind
	VBIOS        string
	Link         Link
	VRAM         Memory
	BusID        string
	Primary      bool
	Paths        AdapterPaths
	UMD          DriverVersion
	ComputeUnits ComputeUnit
	Telemetry    Telemetry
	BAR          ResizableBar
}

func Detect() ([]Adapter, error) {
	return detect()
}

func DeviceIDText(vendor, device uint16) string {
	return fmt.Sprintf("0x%04X:0x%04X", vendor, device)
}

func displayAdapters(devices []pci.Device) []Adapter {
	adapters := make([]Adapter, 0, len(devices))
	for _, device := range devices {
		if device.Class != pci.DisplayControllerClass {
			continue
		}
		vendor, _ := pci.VendorName(device.VendorID)
		adapters = append(adapters, Adapter{
			Name:     device.Name,
			Vendor:   vendor,
			BusID:    device.BusAddress,
			VendorID: device.VendorID,
			DeviceID: device.DeviceID,
			Paths: AdapterPaths{
				InstanceID: device.Address,
			},
		})
	}
	return adapters
}

func detectPCI() ([]Adapter, error) {
	devices, err := pci.Read()
	if err != nil {
		return nil, err
	}
	adapters := displayAdapters(devices)
	for index := range adapters {
		enrichFromPCI(&adapters[index])
	}
	return finalize(adapters), nil
}

func finalize(adapters []Adapter) []Adapter {
	sort.Slice(adapters, func(left, right int) bool {
		return adapters[left].BusID < adapters[right].BusID
	})
	marked := false
	for index := range adapters {
		adapters[index].Index = index
		if adapters[index].Primary {
			marked = true
		}
	}
	if !marked && len(adapters) > 0 {
		adapters[0].Primary = true
	}
	return adapters
}
