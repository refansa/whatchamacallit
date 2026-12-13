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

package collect_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/gpu"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

func fixtureNames(t *testing.T) *pci.Names {
	t.Helper()
	names, err := pci.LoadNames(filepath.Join("..", "..", "pkg", "pci", "testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func graphicsCollector(t *testing.T, adapters []gpu.Adapter, readErr error) collect.Graphics {
	t.Helper()
	names := fixtureNames(t)
	collector := collect.NewGraphics()
	collector.Read = func() ([]gpu.Adapter, error) {
		return adapters, readErr
	}
	collector.Names = func() (*pci.Names, error) {
		return names, nil
	}
	collector.Monitor = func([]gpu.Adapter) {}
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{
			OpenGL:     "4.6",
			Vulkan:     "1.3.275",
			OpenCL:     "3.0",
			RayTracing: true,
		}
	}
	return collector
}

func graphicsAdapters() []gpu.Adapter {
	return []gpu.Adapter{
		{
			Index:      0,
			VendorID:   0x8086,
			DeviceID:   0x5917,
			Driver:     "i915",
			DriverKind: gpu.KindI915,
			VBIOS:      "",
			Link: gpu.Link{
				CurrentGeneration: 3,
				CurrentWidth:      4,
				MaximumGeneration: 4,
				MaximumWidth:      16,
			},
			VRAM: gpu.Memory{
				TotalBytes: 8192 * 1024 * 1024,
			},
			BusID:   "0000:00:02.0",
			Primary: true,
			Paths: gpu.AdapterPaths{
				DRM:    "/sys/class/drm/card0",
				Device: "/sys/class/drm/card0/device",
			},
			UMD: gpu.DriverVersion{
				Version: "24.0.0",
				Source:  gpu.VersionOpenGL,
			},
			ComputeUnits: gpu.ComputeUnit{
				Count: 24,
				Label: "EU",
			},
			Telemetry: gpu.Telemetry{
				Temperature: gpu.Sample{
					Value: 42,
					Known: true,
				},
				Usage: gpu.Sample{
					Value: 12.5,
					Known: true,
				},
				CoreVoltage: gpu.Sample{
					Value: 0.84,
					Known: true,
				},
				Power: gpu.Sample{
					Value: 12.5,
					Known: true,
				},
				CoreClock: gpu.Sample{
					Value: 300,
					Known: true,
				},
			},
		},
		{
			Index:      1,
			VendorID:   0x10de,
			DeviceID:   0x2484,
			Driver:     "nvidia",
			DriverKind: gpu.KindNvidia,
			VBIOS:      "86.04.3B.40.4E",
			Link: gpu.Link{
				CurrentGeneration: 4,
				CurrentWidth:      16,
				MaximumGeneration: 4,
				MaximumWidth:      16,
			},
			VRAM: gpu.Memory{
				UsedBytes:  2 * 1024 * 1024 * 1024,
				TotalBytes: 8 * 1024 * 1024 * 1024,
				UsedKnown:  true,
			},
			BusID: "0000:01:00.0",
			Paths: gpu.AdapterPaths{
				DRM:    "/sys/class/drm/card1",
				Device: "/sys/class/drm/card1/device",
			},
			UMD: gpu.DriverVersion{
				Version: "550.54.14",
				Source:  gpu.VersionVulkan,
			},
			ComputeUnits: gpu.ComputeUnit{
				Count: 46,
				Label: "SM",
			},
			Telemetry: gpu.Telemetry{
				Temperature: gpu.Sample{
					Value: 54,
					Known: true,
				},
				Usage: gpu.Sample{
					Value: 23,
					Known: true,
				},
				Power: gpu.Sample{
					Value: 35.42,
					Known: true,
				},
				CoreClock: gpu.Sample{
					Value: 1920,
					Known: true,
				},
				MemoryClock: gpu.Sample{
					Value: 7000,
					Known: true,
				},
			},
			BAR: gpu.ResizableBar{
				BarBytes:  8 * 1024 * 1024 * 1024,
				VRAMBytes: 8 * 1024 * 1024 * 1024,
				Enabled:   true,
				Known:     true,
			},
		},
	}
}

func labelMap(frame model.Frame) map[string]model.Value {
	values := make(map[string]model.Value, len(frame.Labels))
	for _, label := range frame.Labels {
		values[label.Name] = label.Value
	}
	return values
}

func TestGraphicsLabelOrder(t *testing.T) {
	collector := graphicsCollector(t, graphicsAdapters(), nil)
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	names := make([]string, 0)
	for _, label := range d.Tab("Graphics").Frames[0].Labels {
		names = append(names, label.Name)
	}
	expected := []string{
		"Vendor",
		"Driver",
		"UMD Version",
		"Model",
		"Compute Unit",
		"Device ID",
		"VBIOS",
		"Interface",
		"Temperature",
		"Usage",
		"Core Voltage",
		"Power Avg",
		"Core Clock",
		"Memory Clock",
		"Memory",
		"Resizable BAR",
		"OpenGL",
		"Vulkan",
		"OpenCL",
		"Vulkan Ray Tracing",
		"Bus",
	}
	if len(names) != len(expected) {
		t.Fatalf("label count = %d, want %d", len(names), len(expected))
	}
	for index := range expected {
		if names[index] != expected[index] {
			t.Errorf("label %d = %q, want %q", index, names[index], expected[index])
		}
	}
}

func TestGraphicsComputeUnitFallbacks(t *testing.T) {
	adapter := gpu.Adapter{
		Index:    0,
		VendorID: 0x8086,
		DeviceID: 0x5917,
		BusID:    "0000:00:02.0",
	}
	collector := graphicsCollector(t, []gpu.Adapter{
		adapter,
	}, nil)
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{}
	}
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(d.Tab("Graphics").Frames[0])["Compute Unit"]
	if value.State != model.StateUnknown || value.Detail != "OpenCL not available" {
		t.Errorf("value = %+v", value)
	}
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{
			OpenCL: "3.0",
		}
	}
	d = &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value = labelMap(d.Tab("Graphics").Frames[0])["Compute Unit"]
	if value.State != model.StateUnknown || value.Detail != "OpenCL device not matched by PCI bus id" {
		t.Errorf("value = %+v", value)
	}
}

func TestGraphicsUnknownDeviceUsesHex(t *testing.T) {
	adapter := gpu.Adapter{
		Index:    0,
		VendorID: 0x1234,
		DeviceID: 0x5678,
		BusID:    "0000:02:00.0",
	}
	collector := graphicsCollector(t, []gpu.Adapter{
		adapter,
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := labelMap(d.Tab("Graphics").Frames[0])
	if values["Vendor"].Text != "0x1234" {
		t.Errorf("vendor = %q", values["Vendor"].Text)
	}
	if values["Model"].Text != "0x1234:0x5678" {
		t.Errorf("model = %q", values["Model"].Text)
	}
}

func TestGraphicsUsesAdapterNamesWithoutNamesTable(t *testing.T) {
	collector := graphicsCollector(t, []gpu.Adapter{
		{
			Index:    0,
			Name:     "AMD Radeon HD 7670",
			Vendor:   "AMD",
			BusID:    "0000:03:00.0",
			VendorID: 0x1002,
			DeviceID: 0x675b,
		},
	}, nil)
	collector.Names = func() (*pci.Names, error) {
		return nil, pci.ErrNamesUnavailable
	}

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := labelMap(d.Tab("Graphics").Frames[0])
	if values["Vendor"].Text != "AMD" {
		t.Errorf("vendor = %q", values["Vendor"].Text)
	}
	if values["Model"].Text != "AMD Radeon HD 7670" {
		t.Errorf("model = %q", values["Model"].Text)
	}
}

func TestGraphicsNoAdapterRendersNoFrame(t *testing.T) {
	collector := graphicsCollector(t, nil, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if frames := d.Tab("Graphics").Frames; len(frames) != 0 {
		t.Errorf("frames = %d, want 0", len(frames))
	}
}

func TestGraphicsFailureRendersUnknown(t *testing.T) {
	collector := graphicsCollector(t, nil, errors.New("no drm"))

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Graphics").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if frames[0].Labels[0].Value.State != model.StateUnknown {
		t.Errorf("state = %v", frames[0].Labels[0].Value.State)
	}
}

func TestGraphicsMissingBusIDIsUnknown(t *testing.T) {
	collector := graphicsCollector(t, []gpu.Adapter{
		{
			Index: 0,
		},
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(d.Tab("Graphics").Frames[0])["Bus"]
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
}

func TestGraphicsHidesTheTabWhenEmpty(t *testing.T) {
	collector := graphicsCollector(t, nil, nil)
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if !d.Tab("Graphics").Hidden {
		t.Error("empty Graphics tab should be hidden by default")
	}
}

func TestGraphicsKeepsTheTabWhenHidingIsOff(t *testing.T) {
	cfg := config.Default()
	cfg.HideEmptyGraphics = false
	collector := collect.NewGraphicsWithConfig(&cfg)
	collector.Read = func() ([]gpu.Adapter, error) {
		return nil, nil
	}
	collector.Names = func() (*pci.Names, error) {
		return nil, pci.ErrNamesUnavailable
	}
	collector.Monitor = func([]gpu.Adapter) {}
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{}
	}

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if d.Tab("Graphics").Hidden {
		t.Error("Graphics tab should stay visible when the switch is off")
	}
}
