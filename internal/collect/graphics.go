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
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/gpu"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

const primarySuffix = " (primary)"

type Graphics struct {
	Read      func() ([]gpu.Adapter, error)
	Names     func() (*pci.Names, error)
	APIs      func() gpu.APIs
	Monitor   func([]gpu.Adapter)
	Unit      format.TemperatureUnit
	HideEmpty bool
}

func NewGraphics() Graphics {
	return NewGraphicsWithConfig(nil)
}

func NewGraphicsWithConfig(cfg *config.Config) Graphics {
	hideEmpty := true
	unit := format.Celsius
	if cfg != nil {
		hideEmpty = cfg.HideEmptyGraphics
		unit = cfg.TemperatureUnit
	}
	return Graphics{
		Read:      gpu.Detect,
		Names:     pci.SystemNames,
		APIs:      gpu.SystemAPIs,
		Monitor:   gpu.ReadTelemetry,
		Unit:      unit,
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
			model.CardFrame(0, graphicsLabels(&gpu.Adapter{}, nil, &gpu.APIs{}, g.Unit, err)),
		}
		return nil
	}
	if g.Monitor != nil {
		g.Monitor(adapters)
	}
	names, _ := g.Names()
	apis := g.APIs()
	gpu.AttachProbes(adapters, apis.Devices, apis.OpenGLDriver)
	frames := make([]model.Frame, 0, len(adapters))
	for index := range adapters {
		adapter := &adapters[index]
		frame := model.CardFrame(adapter.Index, graphicsLabels(adapter, names, &apis, g.Unit, nil))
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

func graphicsLabels(adapter *gpu.Adapter, names *pci.Names, apis *gpu.APIs, unit format.TemperatureUnit, readErr error) []model.Label {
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
			Name:  "Driver",
			Value: driverValue(adapter),
		},
		{
			Name:  "UMD Version",
			Value: umdValue(adapter),
		},
		{
			Name:  "Model",
			Value: modelValue(adapter, names),
		},
		{
			Name:  "Compute Unit",
			Value: computeUnitValue(adapter, apis),
		},
		{
			Name:  "Device ID",
			Value: deviceIDValue(adapter),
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
			Name:  "Temperature",
			Value: temperatureValue(adapter.Telemetry.Temperature, unit),
		},
		{
			Name:  "Usage",
			Value: usageValue(adapter.Telemetry.Usage),
		},
		{
			Name:  "Core Voltage",
			Value: coreVoltageValue(adapter.Telemetry.CoreVoltage),
		},
		{
			Name:  "Power Avg",
			Value: powerValue(adapter.Telemetry.Power),
		},
		{
			Name:  "Core Clock",
			Value: clockValue(adapter.Telemetry.CoreClock),
		},
		{
			Name:  "Memory Clock",
			Value: clockValue(adapter.Telemetry.MemoryClock),
		},
		{
			Name:  "Memory",
			Value: memoryValue(adapter.VRAM),
		},
		{
			Name:  "Resizable BAR",
			Value: resizableBarValue(adapter.BAR),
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
	if adapter.Vendor != "" {
		value := model.Known(adapter.Vendor)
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
	if adapter.Name != "" {
		value := model.Known(adapter.Name)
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

func umdValue(adapter *gpu.Adapter) model.Value {
	if adapter.UMD.Version != "" {
		value := model.Known(adapter.UMD.Version)
		value.Detail = umdSourceDetail(adapter.UMD.Source)
		return value
	}
	if runtime.GOOS == "windows" {
		return model.Unavailable("no driver version in the display class registry")
	}
	return model.Unknown("no Vulkan, OpenCL, or OpenGL driver version probe")
}

func umdSourceDetail(source gpu.VersionSource) string {
	switch source {
	case gpu.VersionVulkan:
		return "Vulkan driver info"
	case gpu.VersionOpenCL:
		return "OpenCL driver version"
	case gpu.VersionOpenGL:
		return "glxinfo OpenGL version"
	case gpu.VersionRegistry:
		return "display class registry DriverVersion"
	}
	return ""
}

func computeUnitValue(adapter *gpu.Adapter, apis *gpu.APIs) model.Value {
	if adapter.ComputeUnits.Count > 0 && adapter.ComputeUnits.Label != "" {
		value := model.Known(fmt.Sprintf("%d %s", adapter.ComputeUnits.Count, adapter.ComputeUnits.Label))
		value.Detail = "OpenCL CL_DEVICE_MAX_COMPUTE_UNITS"
		return value
	}
	if apis.OpenCL == "" {
		return model.Unknown("OpenCL not available")
	}
	return model.Unknown("OpenCL device not matched by PCI bus id")
}

func interfaceValue(link gpu.Link) model.Value {
	text, ok := link.Text()
	if !ok {
		return model.Unknown("no PCIe link data")
	}
	return model.Known(text)
}

func temperatureValue(sample gpu.Sample, unit format.TemperatureUnit) model.Value {
	if sample.Known {
		return model.Known(format.Temperature(sample.Value, unit))
	}
	return missingSample("no GPU temperature source")
}

func usageValue(sample gpu.Sample) model.Value {
	if sample.Known {
		return model.Known(format.Percent(sample.Value))
	}
	return missingSample("no GPU usage source")
}

func coreVoltageValue(sample gpu.Sample) model.Value {
	if sample.Known {
		return model.Known(format.Voltage(sample.Value))
	}
	return missingSample("no GPU voltage source")
}

func powerValue(sample gpu.Sample) model.Value {
	if sample.Known {
		return model.Known(fmt.Sprintf("%.2f W", sample.Value))
	}
	return missingSample("no GPU power source")
}

func clockValue(sample gpu.Sample) model.Value {
	if sample.Known {
		return model.Known(format.MHzInt(sample.Value))
	}
	return missingSample("no GPU clock source")
}

func missingSample(detail string) model.Value {
	if runtime.GOOS == "windows" {
		return model.Unavailable("no GPU sensor source on this platform")
	}
	return model.Unknown(detail)
}

func memoryValue(memory gpu.Memory) model.Value {
	text, ok := memory.Text()
	if !ok {
		return model.Unknown("no VRAM data")
	}
	return model.Known(text)
}

func resizableBarValue(bar gpu.ResizableBar) model.Value {
	if runtime.GOOS == "windows" {
		return model.Unavailable("no D3D12 feature query on this platform")
	}
	if !bar.Known {
		return model.Unknown("no BAR or VRAM data")
	}
	if bar.Enabled {
		return model.Known("Enabled")
	}
	return model.Known("Disabled")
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
		return model.Unknown("no PCI location")
	}
	return model.Known(adapter.BusID)
}
