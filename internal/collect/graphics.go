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

package collect

import (
	"context"
	"fmt"
	"runtime"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/gpu"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

const primarySuffix = " (primary)"

type Graphics struct {
	Read      func() ([]gpu.Adapter, error)
	Names     func() (*pci.Names, error)
	APIs      func() gpu.APIs
	HideEmpty bool
}

func NewGraphics() Graphics {
	return NewGraphicsWithConfig(nil)
}

func NewGraphicsWithConfig(cfg *config.Config) Graphics {
	hideEmpty := true
	if cfg != nil {
		hideEmpty = cfg.HideEmptyGraphics
	}
	return Graphics{
		Read:      gpu.Detect,
		Names:     pci.SystemNames,
		APIs:      gpu.SystemAPIs,
		HideEmpty: hideEmpty,
	}
}

func (g Graphics) Name() string {
	return "graphics"
}

func (g Graphics) Fill(ctx context.Context, d *model.Data) error {
	tab := d.Tab("Graphics")
	adapters, err := g.Read()
	if err != nil {
		tab.Hidden = false
		tab.Frames = []model.Frame{
			model.CardFrame(0, graphicsLabels(&gpu.Adapter{}, nil, &gpu.APIs{}, err)),
		}
		return nil
	}
	names, _ := g.Names()
	apis := g.APIs()
	frames := make([]model.Frame, 0, len(adapters))
	for index := range adapters {
		adapter := &adapters[index]
		frame := model.CardFrame(adapter.Index, graphicsLabels(adapter, names, &apis, nil))
		if adapter.Primary {
			frame.Name += primarySuffix
		}
		frames = append(frames, frame)
	}
	tab.Frames = frames
	tab.Hidden = g.HideEmpty && len(frames) == 0
	if tab.Hidden {
		tab.HiddenReason = "no display adapter was found"
	}
	return nil
}

func graphicsLabels(adapter *gpu.Adapter, names *pci.Names, apis *gpu.APIs, readErr error) []model.Label {
	if readErr != nil {
		return []model.Label{
			{
				Name:  "Bus",
				Value: failed(readErr),
			},
		}
	}
	return []model.Label{
		{
			Name:  "Vendor",
			Value: vendorValue(adapter, names),
		},
		{
			Name:  "Model",
			Value: modelValue(adapter, names),
		},
		{
			Name:  "Device ID",
			Value: deviceIDValue(adapter),
		},
		{
			Name:  "Driver",
			Value: driverValue(adapter),
		},
		{
			Name:  "VBIOS",
			Value: model.Known(adapter.VBIOS),
		},
		{
			Name:  "Interface",
			Value: interfaceValue(adapter.Link),
		},
		{
			Name:  "Memory",
			Value: memoryValue(adapter.VRAM),
		},
		{
			Name:  "OpenGL",
			Value: apiValue(apis.OpenGL),
		},
		{
			Name:  "Vulkan",
			Value: apiValue(apis.Vulkan),
		},
		{
			Name:  "OpenCL",
			Value: apiValue(apis.OpenCL),
		},
		{
			Name:  "Vulkan Ray Tracing",
			Value: rayTracingValue(apis),
		},
		{
			Name:  "Bus",
			Value: busValue(adapter),
		},
	}
}

func vendorValue(adapter *gpu.Adapter, names *pci.Names) model.Value {
	if adapter.VendorID == 0 {
		return model.Unknown("no PCI vendor id")
	}
	detail := gpu.DeviceIDText(adapter.VendorID, adapter.DeviceID)
	if name, ok := names.Vendor(adapter.VendorID); ok {
		value := model.Known(name)
		value.Detail = detail
		return value
	}
	value := model.Known(fmt.Sprintf("0x%04X", adapter.VendorID))
	value.Detail = detail
	return value
}

func modelValue(adapter *gpu.Adapter, names *pci.Names) model.Value {
	if adapter.VendorID == 0 || adapter.DeviceID == 0 {
		return model.Unknown("no PCI device id")
	}
	detail := gpu.DeviceIDText(adapter.VendorID, adapter.DeviceID)
	if name, ok := names.Device(adapter.VendorID, adapter.DeviceID); ok {
		value := model.Known(name)
		value.Detail = detail
		return value
	}
	value := model.Known(detail)
	value.Detail = detail
	return value
}

func deviceIDValue(adapter *gpu.Adapter) model.Value {
	if adapter.VendorID == 0 || adapter.DeviceID == 0 {
		return model.Unknown("no PCI ids")
	}
	return model.Known(gpu.DeviceIDText(adapter.VendorID, adapter.DeviceID))
}

func driverValue(adapter *gpu.Adapter) model.Value {
	if runtime.GOOS == "windows" {
		return model.Unavailable("no kernel driver concept")
	}
	if adapter.Driver == "" {
		return model.Unknown("no driver bound")
	}
	return model.Known(adapter.Driver)
}

func interfaceValue(link gpu.Link) model.Value {
	text, ok := link.Text()
	if !ok {
		return model.Unknown("no PCIe link data")
	}
	return model.Known(text)
}

func memoryValue(memory gpu.Memory) model.Value {
	text, ok := memory.Text()
	if !ok {
		return model.Unknown("no VRAM data")
	}
	return model.Known(text)
}

func apiValue(version string) model.Value {
	if runtime.GOOS == "windows" {
		return model.Unavailable("no API probe on this platform")
	}
	if version == "" {
		return model.Unknown("probe returned no version")
	}
	return model.Known(version)
}

func rayTracingValue(apis *gpu.APIs) model.Value {
	if runtime.GOOS == "windows" {
		return model.Unavailable("no API probe on this platform")
	}
	if apis.Vulkan == "" {
		return model.Unknown("Vulkan probe returned no version")
	}
	return model.KnownFlag(apis.RayTracing)
}

func busValue(adapter *gpu.Adapter) model.Value {
	if adapter.BusID == "" {
		return model.Unknown("no PCI address")
	}
	return model.Known(adapter.BusID)
}
